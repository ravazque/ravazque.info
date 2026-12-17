// Package store keeps the awards in one SQLite file: users (login, name, kind, consent), sessions, sections and
// categories, nominees, vetoes and votes (with the voter's login, as the privacy policy says).
package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	_ "modernc.org/sqlite"

	"ravazque.info/awards/internal/rules"
)

//go:embed schema.sql
var schema string

var (
	ErrNotOpen      = errors.New("voting is not open in this category")
	ErrSelf         = errors.New("you cannot vote for yourself")
	ErrLocked       = errors.New("your vote is already cast")
	ErrNotCandidate = errors.New("not a nominee in this category")
	ErrNotFound     = errors.New("not found")
)

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one writer: SQLite's own rule, and plenty for a campus
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	// columns added after the first release: SQLite has no ADD COLUMN IF NOT EXISTS
	for _, c := range [][3]string{{"categories", "reveal_top", "INTEGER NOT NULL DEFAULT 0"}, {"categories", "show_votes", "INTEGER NOT NULL DEFAULT 0"},
		{"categories", "show_names", "INTEGER NOT NULL DEFAULT 1"}, {"categories", "release_at", "INTEGER NOT NULL DEFAULT 0"},
		{"categories", "show_photos", "INTEGER NOT NULL DEFAULT 0"}, {"categories", "strike_vetoed", "INTEGER NOT NULL DEFAULT 0"},
		{"categories", "draft", "INTEGER NOT NULL DEFAULT 0"}, {"categories", "staff_only", "INTEGER NOT NULL DEFAULT 0"}, {"collaborators", "hidden", "INTEGER NOT NULL DEFAULT 0"},
		{"invites", "token", "TEXT NOT NULL DEFAULT ''"}} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`, c[0], c[1]).Scan(&n); err != nil {
			db.Close()
			return nil, err
		}
		if n == 0 {
			if _, err := db.Exec(`ALTER TABLE ` + c[0] + ` ADD COLUMN ` + c[1] + ` ` + c[2]); err != nil {
				db.Close()
				return nil, err
			}
		}
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(n, 0).UTC()
}

// Token is 32 random bytes, base64url.
func Token() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// ---- users and sessions

type User struct {
	ID             int64
	Login, Name    string
	Kind           string
	ConsentVersion int
	ConsentAt      time.Time
	FirstSeen      time.Time
}

// SaveUser records a sign-in: name, kind and consent are refreshed, first_seen kept.
func (s *Store) SaveUser(u User) error {
	_, err := s.db.Exec(`INSERT INTO users (id42, login, display_name, kind, consent_version, consent_at, first_seen)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id42) DO UPDATE SET login = excluded.login, display_name = excluded.display_name, kind = excluded.kind,
		consent_version = excluded.consent_version, consent_at = excluded.consent_at`,
		u.ID, u.Login, u.Name, u.Kind, u.ConsentVersion, unix(u.ConsentAt), unix(u.FirstSeen))
	return err
}

func (s *Store) User(login string) (*User, error) {
	var u User
	var at, first int64
	err := s.db.QueryRow(`SELECT id42, login, display_name, kind, consent_version, consent_at, first_seen FROM users WHERE login = ?`, login).
		Scan(&u.ID, &u.Login, &u.Name, &u.Kind, &u.ConsentVersion, &at, &first)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	u.ConsentAt, u.FirstSeen = fromUnix(at), fromUnix(first)
	return &u, err
}

type Session struct{ Login, CSRF string }

// CreateSession returns the cookie's token; only its hash is stored.
// Invite is a staff member's sign-in link, as the owner made it.
type Invite struct {
	Login, Name string
	ID          int64
}

// CreateInvite gives login a link live for ttl, or hands back the unused one it has (made=false); expired ones go.
func (s *Store) CreateInvite(in Invite, ttl time.Duration, now time.Time) (token string, made bool, err error) {
	if _, err := s.db.Exec(`DELETE FROM invites WHERE expires <= ? AND used = 0`, now.Unix()); err != nil {
		return "", false, err
	}
	err = s.db.QueryRow(`SELECT token FROM invites WHERE login = ? AND used = 0 AND token != '' ORDER BY expires DESC LIMIT 1`, in.Login).Scan(&token)
	if err == nil {
		return token, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", false, err
	}
	token = Token()
	_, err = s.db.Exec(`INSERT INTO invites (hash, login, id42, name, expires, token) VALUES (?, ?, ?, ?, ?, ?)`,
		hash(token), in.Login, in.ID, in.Name, now.Add(ttl).Unix(), token)
	return token, err == nil, err
}

// InviteRow is a link on the owner's page: live (Used zero) or used.
type InviteRow struct {
	Invite
	Token   string
	Expires time.Time
	Used    time.Time
}

// Invites lists the live and the used links, unused first, by login.
func (s *Store) Invites(now time.Time) ([]InviteRow, error) {
	rows, err := s.db.Query(`SELECT login, name, id42, token, expires, used FROM invites WHERE used > 0 OR expires > ?
		ORDER BY used > 0, login`, now.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InviteRow
	for rows.Next() {
		var r InviteRow
		var exp, used int64
		if err := rows.Scan(&r.Login, &r.Name, &r.ID, &r.Token, &exp, &used); err != nil {
			return nil, err
		}
		r.Expires = time.Unix(exp, 0)
		if used > 0 {
			r.Used = time.Unix(used, 0)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RevokeInvite takes back login's unused links.
func (s *Store) RevokeInvite(login string) error {
	_, err := s.db.Exec(`DELETE FROM invites WHERE login = ? AND used = 0`, login)
	return err
}

// Invite is nil unless the token is unused and live; use=true spends it, once whoever asks at the same time.
func (s *Store) Invite(token string, use bool, now time.Time) (*Invite, error) {
	q := `SELECT login, name, id42 FROM invites WHERE hash = ?1 AND used = 0 AND expires > ?2`
	if use {
		q = `UPDATE invites SET used = ?2 WHERE hash = ?1 AND used = 0 AND expires > ?2 RETURNING login, name, id42`
	}
	var in Invite
	err := s.db.QueryRow(q, hash(token), now.Unix()).Scan(&in.Login, &in.Name, &in.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &in, err
}

func (s *Store) CreateSession(login string, ttl time.Duration, now time.Time) (string, error) {
	token := Token()
	_, err := s.db.Exec(`INSERT INTO sessions (hash, login, csrf, expires) VALUES (?, ?, ?, ?)`,
		hash(token), login, Token(), now.Add(ttl).Unix())
	return token, err
}

// Session is nil when the token is unknown or expired; a live one slides to now+ttl.
func (s *Store) Session(token string, ttl time.Duration, now time.Time) (*Session, error) {
	if token == "" {
		return nil, nil
	}
	var se Session
	err := s.db.QueryRow(`UPDATE sessions SET expires = ? WHERE hash = ? AND expires > ? RETURNING login, csrf`,
		now.Add(ttl).Unix(), hash(token), now.Unix()).Scan(&se.Login, &se.CSRF)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &se, err
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE hash = ?`, hash(token))
	return err
}

// DropSessions ends expired sessions and those of users who accepted an older policy (they sign in again).
func (s *Store) DropSessions(policy int, now time.Time) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE expires <= ? OR login NOT IN (SELECT login FROM users WHERE consent_version >= ?)`,
		now.Unix(), policy)
	return err
}

// ---- sections and categories

type Section struct {
	ID               int64
	TitleEN, TitleES string
	Position         int
	Categories       []Category
}

type Category struct {
	ID, SectionID    int64
	TitleEN, TitleES string
	DescEN, DescES   string
	Position         int
	Mode             string // open | list
	From, To         time.Time
	AllowChange      bool
	ShowPhotos       bool // the nominees' 42 photos in the picker
	StrikeVetoed     bool // the vetoed shown struck through in the picker, else left out
	Draft            bool // seen by the admins only: no list, page, vote or result shows it until it is published
	StaffOnly        bool // only staff are nominees (who signed in under StaffConsent, or the admin's own), whoever votes
	Released         bool // published now (Reveal.At may publish it later)
	Reveal           Reveal
}

// Reveal is what a category's published results show, and when a scheduled release comes.
type Reveal struct {
	Top        int  // places shown: 0 = all, 1 = the winner, 3 = the podium (ties at the edge come too)
	Pct, Votes bool // each one's share, each one's count and the total
	Names      bool // display names beside the logins
	At         time.Time
}

func (c Category) Phase(now time.Time) rules.Phase { return rules.PhaseOf(now, c.From, c.To) }

// Visible: its results are out: voting has closed, and it was published or its scheduled time has come.
func (c Category) Visible(now time.Time) bool {
	return c.Phase(now) == rules.Closed && (c.Released || !c.Reveal.At.IsZero() && !now.Before(c.Reveal.At))
}

func (s *Store) SaveSection(x *Section) error {
	if x.ID == 0 {
		r, err := s.db.Exec(`INSERT INTO sections (title_en, title_es, position) VALUES (?, ?, ?)`, x.TitleEN, x.TitleES, x.Position)
		if err != nil {
			return err
		}
		x.ID, err = r.LastInsertId()
		return err
	}
	_, err := s.db.Exec(`UPDATE sections SET title_en = ?, title_es = ?, position = ? WHERE id = ?`, x.TitleEN, x.TitleES, x.Position, x.ID)
	return err
}

// DeleteSection deletes its categories one by one first, so their vetoes and banners go too.
func (s *Store) DeleteSection(id int64) error {
	rows, err := s.db.Query(`SELECT id FROM categories WHERE section_id = ?`, id)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var c int64
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, c := range ids {
		if err := s.DeleteCategory(c); err != nil {
			return err
		}
	}
	_, err = s.db.Exec(`DELETE FROM sections WHERE id = ?`, id)
	return err
}

func (s *Store) SaveCategory(c *Category) error {
	if c.Mode != "list" {
		c.Mode = "open"
	}
	args := []any{c.SectionID, c.TitleEN, c.TitleES, c.DescEN, c.DescES, c.Position, c.Mode, unix(c.From), unix(c.To), c.AllowChange,
		c.ShowPhotos, c.StrikeVetoed, c.Draft, c.StaffOnly}
	if c.ID == 0 {
		r, err := s.db.Exec(`INSERT INTO categories (section_id, title_en, title_es, desc_en, desc_es, position, mode, vote_from, vote_to, allow_change,
			show_photos, strike_vetoed, draft, staff_only) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, args...)
		if err != nil {
			return err
		}
		c.ID, err = r.LastInsertId()
		return err
	}
	_, err := s.db.Exec(`UPDATE categories SET section_id = ?, title_en = ?, title_es = ?, desc_en = ?, desc_es = ?, position = ?, mode = ?,
		vote_from = ?, vote_to = ?, allow_change = ?, show_photos = ?, strike_vetoed = ?, draft = ?, staff_only = ? WHERE id = ?`, append(args, c.ID)...)
	return err
}

// DeleteCategory also drops its vetoes (no foreign key: 0 means every category), so a new category reusing the id starts clean.
func (s *Store) DeleteCategory(id int64) error {
	if id == 0 {
		return ErrNotFound
	}
	if _, err := s.db.Exec(`DELETE FROM categories WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM vetoes WHERE category_id = ?`, id); err != nil {
		return err
	}
	return s.DeleteImage(Banner(id))
}

// Banner is the images key of a category's banner.
func Banner(id int64) string { return "banner:" + strconv.FormatInt(id, 10) }

// UserPhoto is the images key of a signed-in student's 42 photo (taken at sign-in, gone with their data).
func UserPhoto(login string) string { return "user:" + login }

const categoryCols = `id, section_id, title_en, title_es, desc_en, desc_es, position, mode, vote_from, vote_to, allow_change, released, show_pct,
	reveal_top, show_votes, show_names, release_at, show_photos, strike_vetoed, draft, staff_only`

func scanCategory(sc interface{ Scan(...any) error }) (Category, error) {
	var c Category
	var from, to, at int64
	err := sc.Scan(&c.ID, &c.SectionID, &c.TitleEN, &c.TitleES, &c.DescEN, &c.DescES, &c.Position, &c.Mode, &from, &to,
		&c.AllowChange, &c.Released, &c.Reveal.Pct, &c.Reveal.Top, &c.Reveal.Votes, &c.Reveal.Names, &at, &c.ShowPhotos, &c.StrikeVetoed, &c.Draft, &c.StaffOnly)
	c.From, c.To, c.Reveal.At = fromUnix(from), fromUnix(to), fromUnix(at)
	return c, err
}

func (s *Store) Category(id int64) (*Category, error) {
	c, err := scanCategory(s.db.QueryRow(`SELECT `+categoryCols+` FROM categories WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

// Sections lists every section with its categories, in their order.
func (s *Store) Sections() ([]Section, error) {
	rows, err := s.db.Query(`SELECT id, title_en, title_es, position FROM sections ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	var out []Section
	at := map[int64]int{}
	for rows.Next() {
		var x Section
		if err := rows.Scan(&x.ID, &x.TitleEN, &x.TitleES, &x.Position); err != nil {
			rows.Close()
			return nil, err
		}
		at[x.ID] = len(out)
		out = append(out, x)
	}
	rows.Close()
	rows, err = s.db.Query(`SELECT ` + categoryCols + ` FROM categories ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		if i, ok := at[c.SectionID]; ok {
			out[i].Categories = append(out[i].Categories, c)
		}
	}
	return out, rows.Err()
}

// SetDraft hides a category (or every one of a section's) from everyone but the admins (on) or shows it again; its votes
// and results stay as they were.
func (s *Store) SetDraft(category, section int64, on bool) error {
	col, id := "id", category
	if section > 0 {
		col, id = "section_id", section
	}
	_, err := s.db.Exec(`UPDATE categories SET draft = ? WHERE `+col+` = ?`, on, id)
	return err
}

// Release publishes a category's results (or every one of a section's) with what rv shows: now when rv.At is zero,
// else at rv.At; on=false hides them and drops a schedule. Results never go out while people can still vote, nor before
// they could: a release now skips categories not closed, a scheduled one keeps them hidden until they close. It returns
// how many will not show (now, or at rv.At).
func (s *Store) Release(category, section int64, on bool, rv Reveal, now time.Time) (int, error) {
	col, id := "id", category
	if section > 0 {
		col, id = "section_id", section
	}
	closedBy := "vote_from > 0 AND vote_to > 0 AND vote_from <= ?1 AND vote_to <= ?1"
	where, released, t := " AND "+closedBy, true, now
	switch {
	case !on:
		where, released, rv = "", false, Reveal{}
	case !rv.At.IsZero():
		where, released, t = "", false, rv.At
	}
	r, err := s.db.Exec(`UPDATE categories SET released = ?2, show_pct = ?3, reveal_top = ?4, show_votes = ?5, show_names = ?6,
		release_at = ?7 WHERE `+col+` = ?8`+where, t.Unix(), released, rv.Pct, rv.Top, rv.Votes, rv.Names, unix(rv.At), id)
	if err != nil {
		return 0, err
	}
	if _, err := r.RowsAffected(); err != nil {
		return 0, err
	}
	if !on {
		return 0, nil
	}
	var held int
	if err := s.db.QueryRow(`SELECT count(*) FROM categories WHERE `+col+` = ?2 AND NOT (`+closedBy+`)`, t.Unix(), id).Scan(&held); err != nil {
		return 0, err
	}
	if released {
		if err := s.SetSetting("last_release", strconv.FormatInt(now.Unix(), 10)); err != nil {
			return 0, err
		}
	}
	return held, nil
}

// SetSectionWindow gives every category of a section the same voting window.
func (s *Store) SetSectionWindow(section int64, from, to time.Time) error {
	_, err := s.db.Exec(`UPDATE categories SET vote_from = ?, vote_to = ? WHERE section_id = ?`, unix(from), unix(to), section)
	return err
}

// ---- nominees and vetoes

type Person struct{ Login, Name string }

func (s *Store) people(q string, args ...any) ([]Person, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Person{}
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.Login, &p.Name); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) AddNominee(category int64, p Person) error {
	_, err := s.db.Exec(`INSERT INTO nominees (category_id, login, display_name) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET display_name = excluded.display_name`, category, p.Login, p.Name)
	return err
}

func (s *Store) RemoveNominee(category int64, login string) error {
	_, err := s.db.Exec(`DELETE FROM nominees WHERE category_id = ? AND login = ?`, category, login)
	return err
}

func (s *Store) Nominees(category int64) ([]Person, error) {
	return s.people(`SELECT login, display_name FROM nominees WHERE category_id = ? ORDER BY login`, category)
}

// Veto keeps login out of a category's nominees; category 0 = out of all of them.
func (s *Store) Veto(category int64, login string) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO vetoes (category_id, login) VALUES (?, ?)`, category, login)
	return err
}

func (s *Store) Unveto(category int64, login string) error {
	_, err := s.db.Exec(`DELETE FROM vetoes WHERE category_id = ? AND login = ?`, category, login)
	return err
}

func (s *Store) Vetoes(category int64) ([]string, error) {
	rows, err := s.db.Query(`SELECT login FROM vetoes WHERE category_id = ? ORDER BY login`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

type querier interface {
	Query(string, ...any) (*sql.Rows, error)
}

// StaffConsent: the first policy naming staff among the nominees (owner, 2026-12-16); staff who accepted only an older
// one are left out until they sign in again.
const StaffConsent = 7

// candidates: 'open' = everyone who signed in (staff once they accepted StaffConsent) + the admin's nominees; 'list' = the admin's only;
// never the vetoed nor `except` (the voter).
func candidates(q querier, c Category, except string) ([]Person, error) {
	return people(q, c, except, "NOT IN")
}

// Vetoed: who would be candidates (as candidates says) but for a veto, here or in every category.
func (s *Store) Vetoed(c Category, except string) ([]Person, error) {
	return people(s.db, c, except, "IN")
}

func people(q querier, c Category, except, vetoed string) ([]Person, error) {
	pool := `SELECT login, display_name FROM nominees WHERE category_id = ?1`
	if c.Mode == "open" {
		pool += ` UNION SELECT login, display_name FROM users WHERE (kind != 'staff' OR consent_version >= ` + strconv.Itoa(StaffConsent) + `) AND login NOT IN (SELECT login FROM nominees WHERE category_id = ?1)`
	}
	only := ""
	if c.StaffOnly {
		only = ` AND (login IN (SELECT login FROM nominees WHERE category_id = ?1) OR login IN (SELECT login FROM users WHERE kind = 'staff' AND consent_version >= ` + strconv.Itoa(StaffConsent) + `))`
	}
	rows, err := q.Query(`SELECT login, display_name FROM (`+pool+`)
		WHERE login != ?2`+only+` AND login `+vetoed+` (SELECT login FROM vetoes WHERE category_id IN (0, ?1)) ORDER BY login`, c.ID, except)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Person{}
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.Login, &p.Name); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Candidates(c Category, except string) ([]Person, error) {
	return candidates(s.db, c, except)
}

// ---- votes

// Vote casts voter's vote in a category: open window, not themselves, a nominee, and once unless the admin allows changes.
func (s *Store) Vote(category int64, voter, voterKind, nominee string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c, err := scanCategory(tx.QueryRow(`SELECT `+categoryCols+` FROM categories WHERE id = ?`, category))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if c.Draft || c.Phase(now) != rules.Open {
		return ErrNotOpen
	}
	if voter == nominee {
		return ErrSelf
	}
	var had int
	if err := tx.QueryRow(`SELECT count(*) FROM votes WHERE category_id = ? AND voter_login = ?`, category, voter).Scan(&had); err != nil {
		return err
	}
	if had > 0 && !c.AllowChange {
		return ErrLocked
	}
	pool, err := candidates(tx, c, voter)
	if err != nil {
		return err
	}
	found := false
	for _, p := range pool {
		found = found || p.Login == nominee
	}
	if !found {
		return ErrNotCandidate
	}
	if _, err := tx.Exec(`INSERT INTO votes (category_id, voter_login, nominee_login, voter_kind, at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET nominee_login = excluded.nominee_login, voter_kind = excluded.voter_kind, at = excluded.at`,
		category, voter, nominee, voterKind, now.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

// MyVotes maps category id → the nominee voter chose.
func (s *Store) MyVotes(voter string) (map[int64]string, error) {
	rows, err := s.db.Query(`SELECT category_id, nominee_login FROM votes WHERE voter_login = ?`, voter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id int64
		var n string
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

type Tally struct {
	Login, Name string
	Votes       int
	Rank        int // ties share a rank (1, 1, 3)
}

// Result is a category's count, most votes first (ties by login, same rank), and the total.
// Result: a category's tally; staff=false leaves staff's votes out (the panel until the owner's key is given).
func (s *Store) Result(category int64, staff bool) ([]Tally, int, error) {
	rows, err := s.db.Query(`SELECT v.nominee_login, COALESCE(u.display_name, n.display_name, v.nominee_login), count(*) AS c
		FROM votes v LEFT JOIN users u ON u.login = v.nominee_login
		LEFT JOIN nominees n ON n.category_id = v.category_id AND n.login = v.nominee_login
		WHERE v.category_id = ? AND (? OR v.voter_kind <> 'staff') GROUP BY v.nominee_login ORDER BY c DESC, v.nominee_login`, category, staff)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, total := []Tally{}, 0
	for rows.Next() {
		var t Tally
		if err := rows.Scan(&t.Login, &t.Name, &t.Votes); err != nil {
			return nil, 0, err
		}
		total += t.Votes
		t.Rank = len(out) + 1
		if len(out) > 0 && out[len(out)-1].Votes == t.Votes {
			t.Rank = out[len(out)-1].Rank
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

// VotesBy: who voted for each nominee of a category (their logins, sorted; "anon-…" once purged). For the admins only:
// the policy shows voters to nobody else.
func (s *Store) VotesBy(category int64, staff bool) (map[string][]string, error) {
	rows, err := s.db.Query(`SELECT nominee_login, voter_login FROM votes WHERE category_id = ? AND (? OR voter_kind <> 'staff')
		ORDER BY nominee_login, voter_login`, category, staff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var n, v string
		if err := rows.Scan(&n, &v); err != nil {
			return nil, err
		}
		out[n] = append(out[n], v)
	}
	return out, rows.Err()
}

// Voter is someone who voted and is still known by their 42 id (their user row was not deleted).
type Voter struct {
	ID    int64
	Login string
}

func (s *Store) Voters() ([]Voter, error) {
	rows, err := s.db.Query(`SELECT DISTINCT u.id42, u.login FROM votes v JOIN users u ON u.login = v.voter_login ORDER BY u.id42`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Voter
	for rows.Next() {
		var v Voter
		if err := rows.Scan(&v.ID, &v.Login); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// NotVoted: everyone who signed in and has cast no vote in the category.
func (s *Store) NotVoted(category int64) ([]Person, error) {
	return s.people(`SELECT login, display_name FROM users WHERE login NOT IN (SELECT voter_login FROM votes WHERE category_id = ?)
		ORDER BY login`, category)
}

func (s *Store) SaveCheck(login, kindNow string, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO voter_checks (login, kind_now, checked_at) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET kind_now = excluded.kind_now, checked_at = excluded.checked_at`, login, kindNow, now.Unix())
	return err
}

type StateRow struct {
	Then, Now string // Now "" = not checked
	N         int
}

// VoterStates counts voters by their state when voting and their state at the last check; category 0 = every voter once
// (their state at their latest vote).
func (s *Store) VoterStates(category int64) ([]StateRow, error) {
	src := `SELECT voter_login, voter_kind FROM votes WHERE category_id = ?`
	args := []any{category}
	if category == 0 {
		src = `SELECT voter_login, voter_kind FROM votes v WHERE at = (SELECT max(at) FROM votes WHERE voter_login = v.voter_login) GROUP BY voter_login`
		args = nil
	}
	rows, err := s.db.Query(`SELECT x.voter_kind, COALESCE(c.kind_now, ''), count(*) FROM (`+src+`) x
		LEFT JOIN voter_checks c ON c.login = x.voter_login GROUP BY 1, 2 ORDER BY 3 DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StateRow{}
	for rows.Next() {
		var r StateRow
		if err := rows.Scan(&r.Then, &r.Now, &r.N); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- privacy

// DeleteUser is "Delete my data": the user row, sessions, candidacies, the check of their state, and the votes they cast
// or received in categories still open or not started (closed ones keep their count).
func (s *Store) DeleteUser(login string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM votes WHERE (voter_login = ?1 OR nominee_login = ?1)
			AND category_id IN (SELECT id FROM categories WHERE vote_to = 0 OR vote_to > ?2)`,
		`DELETE FROM nominees WHERE login = ?1`,
		`DELETE FROM sessions WHERE login = ?1`,
		`DELETE FROM voter_checks WHERE login = ?1`,
		`DELETE FROM signins WHERE login = ?1`,
		`DELETE FROM users WHERE login = ?1`,
		`DELETE FROM images WHERE key IN (SELECT 'collab:' || id FROM collaborators WHERE login = ?1) OR key = 'user:' || ?1`,
		`DELETE FROM collaborators WHERE login = ?1`,
		`DELETE FROM admins WHERE login = ?1`,
	} {
		if _, err := tx.Exec(q, login, now.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Purge, once every category is released and `days` have passed since the last release: voters become anonymous
// (results stay), users, sessions and state checks go; drafts, never published, hold nothing back. It reports whether it ran.
func (s *Store) Purge(days int, now time.Time) (bool, error) {
	last, _ := strconv.ParseInt(s.Setting("last_release"), 10, 64)
	var pending, total int
	var came int64 // the latest scheduled release that has come
	if err := s.db.QueryRow(`SELECT count(*) FILTER (WHERE released = 0 AND NOT (release_at > 0 AND release_at <= ?1)), count(*),
		coalesce(max(release_at) FILTER (WHERE release_at <= ?1), 0) FROM categories WHERE draft = 0`, now.Unix()).Scan(&pending, &total, &came); err != nil {
		return false, err
	}
	last = max(last, came)
	if days <= 0 || last == 0 || total == 0 || pending > 0 || now.Before(time.Unix(last, 0).AddDate(0, 0, days)) {
		return false, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`UPDATE votes SET voter_login = 'anon-' || rowid, voter_kind = '' WHERE voter_login NOT LIKE 'anon-%'`,
		`DELETE FROM voter_checks`, `DELETE FROM invites`, `DELETE FROM signins`, `DELETE FROM sessions`, `DELETE FROM users`, `DELETE FROM images WHERE key LIKE 'user:%'`,
	} {
		if _, err := tx.Exec(q); err != nil {
			return false, fmt.Errorf("purge: %w", err)
		}
	}
	return true, tx.Commit()
}

// ---- settings

func (s *Store) Setting(key string) string {
	var v string
	s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// ---- sign-ins

// SignIn is one sign-in let in: its login, the name they had then (empty once they are gone), their state and when.
type SignIn struct {
	Login, Name, Kind string
	At                time.Time
}

func (s *Store) RecordSignIn(login, kind string, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO signins (login, kind, at) VALUES (?, ?, ?)`, login, kind, now.Unix())
	return err
}

// SignIns: the latest limit, newest first.
func (s *Store) SignIns(limit int) ([]SignIn, error) {
	rows, err := s.db.Query(`SELECT s.login, coalesce(u.display_name, ''), s.kind, s.at FROM signins s LEFT JOIN users u ON u.login = s.login
		ORDER BY s.at DESC, s.rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SignIn{}
	for rows.Next() {
		var x SignIn
		var at int64
		if err := rows.Scan(&x.Login, &x.Name, &x.Kind, &at); err != nil {
			return nil, err
		}
		x.At = time.Unix(at, 0)
		out = append(out, x)
	}
	return out, rows.Err()
}

// ---- collaborators

type Collaborator struct {
	ID             int64
	Login, Name    string // Login may be empty: a credit only
	RoleEN, RoleES string
	Links          string // one https URL a line
	Position       int
	PhotoAt        int64 // when their photo was stored; 0 = none
	Hidden         bool  // kept for the admins, off the landing (and their photo with it)
}

// SetCollaboratorHidden takes a collaborator off the landing (on) or puts them back.
func (s *Store) SetCollaboratorHidden(id int64, on bool) error {
	_, err := s.db.Exec(`UPDATE collaborators SET hidden = ? WHERE id = ?`, on, id)
	return err
}

// CollabPhoto is the images key of collaborator id's photo.
func CollabPhoto(id int64) string { return "collab:" + strconv.FormatInt(id, 10) }

func (s *Store) SaveCollaborator(c *Collaborator) error {
	if c.ID == 0 {
		r, err := s.db.Exec(`INSERT INTO collaborators (login, name, role_en, role_es, url, position) VALUES (?, ?, ?, ?, ?, ?)`,
			c.Login, c.Name, c.RoleEN, c.RoleES, c.Links, c.Position)
		if err != nil {
			return err
		}
		c.ID, err = r.LastInsertId()
		return err
	}
	_, err := s.db.Exec(`UPDATE collaborators SET login = ?, name = ?, role_en = ?, role_es = ?, url = ?, position = ? WHERE id = ?`,
		c.Login, c.Name, c.RoleEN, c.RoleES, c.Links, c.Position, c.ID)
	return err
}

func (s *Store) DeleteCollaborator(id int64) error {
	if err := s.DeleteImage(CollabPhoto(id)); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM collaborators WHERE id = ?`, id)
	return err
}

func (s *Store) Collaborators() ([]Collaborator, error) {
	rows, err := s.db.Query(`SELECT c.id, c.login, c.name, c.role_en, c.role_es, c.url, c.position, coalesce(i.at, 0), c.hidden FROM collaborators c
		LEFT JOIN images i ON i.key = 'collab:' || c.id ORDER BY c.position, c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Collaborator{}
	for rows.Next() {
		var c Collaborator
		if err := rows.Scan(&c.ID, &c.Login, &c.Name, &c.RoleEN, &c.RoleES, &c.Links, &c.Position, &c.PhotoAt, &c.Hidden); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ---- images

type Image struct {
	Type string
	Data []byte
	At   int64
}

func (s *Store) SetImage(key, typ string, data []byte, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO images (key, type, data, at) VALUES (?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET type = excluded.type, data = excluded.data, at = excluded.at`, key, typ, data, now.Unix())
	return err
}

// Image is nil when key has none.
func (s *Store) Image(key string) (*Image, error) {
	var im Image
	err := s.db.QueryRow(`SELECT type, data, at FROM images WHERE key = ?`, key).Scan(&im.Type, &im.Data, &im.At)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &im, err
}

// ImageAt is when key's image was stored (its version in URLs); 0 when none.
func (s *Store) ImageAt(key string) int64 {
	var n int64
	s.db.QueryRow(`SELECT at FROM images WHERE key = ?`, key).Scan(&n)
	return n
}

// ImagesAt: every image whose key starts with prefix, with when it was stored.
func (s *Store) ImagesAt(prefix string) map[string]int64 {
	out := map[string]int64{}
	rows, err := s.db.Query(`SELECT key, at FROM images WHERE substr(key, 1, length(?1)) = ?1`, prefix)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var at int64
		if rows.Scan(&k, &at) == nil {
			out[k] = at
		}
	}
	return out
}

func (s *Store) DeleteImage(key string) error {
	_, err := s.db.Exec(`DELETE FROM images WHERE key = ?`, key)
	return err
}

// ---- admins

type Admin struct{ Login, Role string }

// SetAdmin gives login a role, admin or co_admin (the table's CHECK refuses any other).
func (s *Store) SetAdmin(login, role string) error {
	_, err := s.db.Exec(`INSERT INTO admins (login, role) VALUES (?, ?) ON CONFLICT DO UPDATE SET role = excluded.role`, login, role)
	return err
}

func (s *Store) RemoveAdmin(login string) error {
	_, err := s.db.Exec(`DELETE FROM admins WHERE login = ?`, login)
	return err
}

func (s *Store) Admins() ([]Admin, error) {
	rows, err := s.db.Query(`SELECT login, role FROM admins ORDER BY login`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Admin{}
	for rows.Next() {
		var a Admin
		if err := rows.Scan(&a.Login, &a.Role); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AdminRole is login's role in the admins table; empty when none.
func (s *Store) AdminRole(login string) string {
	var r string
	s.db.QueryRow(`SELECT role FROM admins WHERE login = ?`, login).Scan(&r)
	return r
}

// LastVoteTo is the latest end of any category's voting; zero when none has one.
func (s *Store) LastVoteTo() time.Time {
	var n int64
	s.db.QueryRow(`SELECT coalesce(max(vote_to), 0) FROM categories WHERE draft = 0`).Scan(&n)
	return fromUnix(n)
}
