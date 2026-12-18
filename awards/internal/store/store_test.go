package store

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fixture: users ana, bob, cai (student) and sam (staff); one open category in a window around now.
func fixture(t *testing.T) (*Store, *Category) {
	s := open(t)
	for i, l := range []string{"ana", "bob", "cai", "sam"} {
		kind := "student"
		if l == "sam" {
			kind = "staff"
		}
		must(t, s.SaveUser(User{ID: int64(900001 + i), Login: l, Name: l + " name", Kind: kind, ConsentVersion: 1, ConsentAt: now, FirstSeen: now}))
	}
	sec := &Section{TitleEN: "S", TitleES: "S"}
	must(t, s.SaveSection(sec))
	c := &Category{SectionID: sec.ID, TitleEN: "C", TitleES: "C", From: now.Add(-time.Hour), To: now.Add(time.Hour)}
	must(t, s.SaveCategory(c))
	return s, c
}

func logins(ps []Person) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Login)
	}
	return out
}

func TestCandidates(t *testing.T) {
	s, c := fixture(t)
	ps, err := s.Candidates(*c, "ana")
	must(t, err)
	if got := logins(ps); len(got) != 2 || got[0] != "bob" || got[1] != "cai" {
		t.Fatalf("open pool without self and staff who accepted no policy naming them: %v", got)
	}
	must(t, s.SaveUser(User{ID: 900004, Login: "sam", Name: "sam name", Kind: "staff", ConsentVersion: StaffConsent, ConsentAt: now, FirstSeen: now}))
	if ps, _ := s.Candidates(*c, "ana"); len(ps) != 3 || ps[2].Login != "sam" {
		t.Fatalf("staff who accepted the policy that names them are nominees: %v", logins(ps))
	}
	must(t, s.SaveUser(User{ID: 900004, Login: "sam", Name: "sam name", Kind: "staff", ConsentVersion: 1, ConsentAt: now, FirstSeen: now}))
	must(t, s.Veto(0, "cai"))
	must(t, s.AddNominee(c.ID, Person{"zoe", "Zoe"}))
	ps, _ = s.Candidates(*c, "ana")
	if got := logins(ps); len(got) != 2 || got[0] != "bob" || got[1] != "zoe" {
		t.Fatalf("global veto and added nominee: %v", got)
	}
	c.Mode = "list"
	must(t, s.SaveCategory(c))
	ps, _ = s.Candidates(*c, "ana")
	if got := logins(ps); len(got) != 1 || got[0] != "zoe" {
		t.Fatalf("list mode: %v", got)
	}
	must(t, s.Veto(c.ID, "zoe"))
	ps, _ = s.Candidates(*c, "ana")
	if len(ps) != 0 {
		t.Fatalf("category veto: %v", logins(ps))
	}
}

func TestVote(t *testing.T) {
	s, c := fixture(t)
	if err := s.Vote(c.ID, "ana", "student", "ana", now); !errors.Is(err, ErrSelf) {
		t.Error("self vote:", err)
	}
	if err := s.Vote(c.ID, "ana", "student", "sam", now); !errors.Is(err, ErrNotCandidate) {
		t.Error("staff under an older policy is no nominee:", err)
	}
	if err := s.Vote(c.ID, "ana", "student", "bob", now.Add(2*time.Hour)); !errors.Is(err, ErrNotOpen) {
		t.Error("after the window:", err)
	}
	must(t, s.Vote(c.ID, "ana", "student", "bob", now))
	if err := s.Vote(c.ID, "ana", "student", "cai", now); !errors.Is(err, ErrLocked) {
		t.Error("second vote:", err)
	}
	c.AllowChange = true
	must(t, s.SaveCategory(c))
	must(t, s.Vote(c.ID, "ana", "student", "cai", now))
	must(t, s.Vote(c.ID, "bob", "blackholed", "cai", now))
	res, total, err := s.Result(c.ID, true)
	must(t, err)
	if total != 2 || len(res) != 1 || res[0].Login != "cai" || res[0].Votes != 2 || res[0].Name != "cai name" {
		t.Fatalf("result %v %d", res, total)
	}
	must(t, s.Vote(c.ID, "cai", "student", "bob", now))
	must(t, s.Vote(c.ID, "sam", "staff", "bob", now))
	res, _, _ = s.Result(c.ID, true)
	if res[0].Rank != 1 || res[1].Rank != 1 {
		t.Fatalf("a tie shares first place: %v", res)
	}
	if res, total, _ := s.Result(c.ID, false); total != 3 || res[0].Login != "cai" || res[0].Votes != 2 {
		t.Fatalf("without staff's votes: %v %d", res, total)
	}
	if by, _ := s.VotesBy(c.ID, false); len(by["bob"]) != 1 || by["bob"][0] != "cai" {
		t.Fatalf("voters without staff: %v", by)
	}
	if by, _ := s.VotesBy(c.ID, true); len(by["bob"]) != 2 {
		t.Fatalf("voters with staff: %v", by)
	}
	mine, _ := s.MyVotes("ana")
	if mine[c.ID] != "cai" {
		t.Error("my votes", mine)
	}
}

func TestVoterStates(t *testing.T) {
	s, c := fixture(t)
	must(t, s.Vote(c.ID, "ana", "student", "bob", now))
	must(t, s.Vote(c.ID, "bob", "student", "ana", now))
	vs, _ := s.Voters()
	if len(vs) != 2 || vs[0].ID != 900001 {
		t.Fatalf("voters %v", vs)
	}
	must(t, s.SaveCheck("ana", "blackholed", now))
	rows, err := s.VoterStates(0)
	must(t, err)
	want := map[string]int{"student>blackholed": 1, "student>": 1}
	for _, r := range rows {
		if want[r.Then+">"+r.Now] != r.N {
			t.Errorf("row %v", r)
		}
	}
	if len(rows) != 2 {
		t.Errorf("rows %v", rows)
	}
}

func TestSessions(t *testing.T) {
	s, _ := fixture(t)
	tok, err := s.CreateSession("ana", time.Hour, now)
	must(t, err)
	se, _ := s.Session(tok, time.Hour, now.Add(30*time.Minute))
	if se == nil || se.Login != "ana" || se.CSRF == "" {
		t.Fatal("live session", se)
	}
	if se, _ := s.Session(tok, time.Hour, now.Add(89*time.Minute)); se == nil {
		t.Fatal("the session slides")
	}
	if se, _ := s.Session(tok, time.Hour, now.Add(3*time.Hour)); se != nil {
		t.Fatal("expired")
	}
	tok, _ = s.CreateSession("ana", time.Hour, now)
	must(t, s.DropSessions(2, now)) // ana accepted policy 1
	if se, _ := s.Session(tok, time.Hour, now); se != nil {
		t.Fatal("older policy ends the session")
	}
}

func TestDeleteUser(t *testing.T) {
	s, c := fixture(t)
	sec := &Section{TitleEN: "S2", TitleES: "S2"}
	must(t, s.SaveSection(sec))
	old := &Category{SectionID: sec.ID, TitleEN: "Old", TitleES: "Old", From: now.Add(-3 * time.Hour), To: now.Add(-2 * time.Hour)}
	must(t, s.SaveCategory(old))
	must(t, s.Vote(old.ID, "ana", "student", "bob", now.Add(-150*time.Minute)))
	must(t, s.Vote(c.ID, "ana", "student", "bob", now))
	must(t, s.Vote(c.ID, "cai", "student", "ana", now))
	must(t, s.DeleteUser("ana", now))
	if _, err := s.User("ana"); !errors.Is(err, ErrNotFound) {
		t.Error("user row stays:", err)
	}
	if _, n, _ := s.Result(c.ID, true); n != 0 {
		t.Error("open category keeps votes by or for ana:", n)
	}
	if _, n, _ := s.Result(old.ID, true); n != 1 {
		t.Error("closed category must keep its count:", n)
	}
}

func TestPurge(t *testing.T) {
	s, c := fixture(t)
	must(t, s.Vote(c.ID, "ana", "student", "bob", now))
	if ran, _ := s.Purge(30, now); ran {
		t.Fatal("nothing released yet")
	}
	_, err := s.Release(c.ID, 0, true, Reveal{}, now.Add(2*time.Hour))
	must(t, err)
	must(t, s.SaveCategory(&Category{SectionID: c.SectionID, TitleEN: "D", Draft: true})) // never published: holds nothing back
	if ran, _ := s.Purge(30, now.AddDate(0, 0, 29)); ran {
		t.Fatal("too early")
	}
	late := &Category{SectionID: c.SectionID, TitleEN: "Late", From: now, To: now.Add(time.Hour)}
	must(t, s.SaveCategory(late))
	if ran, _ := s.Purge(30, now.AddDate(0, 0, 31)); ran {
		t.Fatal("a category still unpublished holds it back")
	}
	_, err = s.Release(late.ID, 0, true, Reveal{}, now.Add(2*time.Hour))
	must(t, err)
	ran, err := s.Purge(30, now.AddDate(0, 0, 31))
	must(t, err)
	if !ran {
		t.Fatal("should purge")
	}
	res, total, _ := s.Result(c.ID, true)
	if total != 1 || res[0].Login != "bob" {
		t.Fatal("results survive the purge", res)
	}
	if mine, _ := s.MyVotes("ana"); len(mine) != 0 {
		t.Fatal("voter still named")
	}
	if _, err := s.User("ana"); !errors.Is(err, ErrNotFound) {
		t.Fatal("users must go")
	}
}

func TestReleaseSection(t *testing.T) {
	s, c := fixture(t)
	open := &Category{SectionID: c.SectionID, TitleEN: "Open", From: now, To: now.Add(5 * time.Hour)}
	must(t, s.SaveCategory(open))
	held, err := s.Release(0, c.SectionID, true, Reveal{Pct: true}, now.Add(2*time.Hour))
	must(t, err)
	got, _ := s.Category(c.ID)
	if !got.Released || !got.Reveal.Pct {
		t.Fatal("section release", got)
	}
	if o, _ := s.Category(open.ID); held != 1 || o.Released {
		t.Fatal("a category still open must stay hidden", held, o.Released)
	}
}

// Results never go out while people can still vote (or before they could).
func TestReleaseOnlyClosed(t *testing.T) {
	s, c := fixture(t)
	if held, err := s.Release(c.ID, 0, true, Reveal{}, now); err != nil || held != 1 {
		t.Fatal("open category released", held, err)
	}
	soon := &Category{SectionID: c.SectionID, TitleEN: "Soon"}
	must(t, s.SaveCategory(soon))
	if held, _ := s.Release(soon.ID, 0, true, Reveal{}, now); held != 1 {
		t.Fatal("upcoming category released", held)
	}
	for _, id := range []int64{c.ID, soon.ID} {
		if got, _ := s.Category(id); got.Released {
			t.Fatal("released", id)
		}
	}
	if held, err := s.Release(c.ID, 0, false, Reveal{}, now); err != nil || held != 0 {
		t.Fatal("hiding is always allowed", held, err)
	}
}

func TestCollaborators(t *testing.T) {
	s, c := fixture(t)
	a := &Collaborator{Login: "ana", Name: "Ana", RoleEN: "Design", RoleES: "Diseño", Links: "https://example.invalid/ana", Position: 2}
	must(t, s.SaveCollaborator(a))
	must(t, s.SetImage(CollabPhoto(a.ID), "image/jpeg", []byte("jpg"), now))
	must(t, s.SaveCollaborator(&Collaborator{Name: "Friend", RoleEN: "Ideas", Position: 1}))
	list, err := s.Collaborators()
	must(t, err)
	if len(list) != 2 || list[0].Name != "Friend" || list[1].ID != a.ID || list[1].PhotoAt != now.Unix() || list[0].PhotoAt != 0 {
		t.Fatalf("by position: %+v", list)
	}
	must(t, s.SetAdmin("ana", "co_admin"))
	if got := s.LastVoteTo(); !got.Equal(c.To) {
		t.Fatalf("last vote_to %v, want %v", got, c.To)
	}
	must(t, s.DeleteUser("ana", now)) // delete my data takes the credit and the role too
	if list, _ := s.Collaborators(); len(list) != 1 || s.AdminRole("ana") != "" || s.ImageAt(CollabPhoto(a.ID)) != 0 {
		t.Fatalf("after delete: %+v", list)
	}
	must(t, s.DeleteCollaborator(list[0].ID))
	if list, _ := s.Collaborators(); len(list) != 0 {
		t.Fatal("deleted")
	}
}

func TestAdminsAndCoAdminMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s, err := Open(path)
	must(t, err)
	// a co-admin from before the admins table: a collaborator with the flag
	_, err = s.db.Exec(`INSERT INTO collaborators (login, name, co_admin) VALUES ('ana', 'Ana', 1), ('', 'Credit only', 1)`)
	must(t, err)
	s.Close()
	if s, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if r := s.AdminRole("ana"); r != "co_admin" {
		t.Fatal("migrated co-admin", r)
	}
	must(t, s.SetAdmin("bob", "admin"))
	must(t, s.SetAdmin("ana", "admin"))
	if err := s.SetAdmin("cai", "root"); err == nil {
		t.Fatal("unknown role accepted")
	}
	list, err := s.Admins()
	must(t, err)
	if len(list) != 2 || list[0] != (Admin{"ana", "admin"}) || list[1] != (Admin{"bob", "admin"}) {
		t.Fatal("admins", list)
	}
	must(t, s.RemoveAdmin("ana"))
	if s.AdminRole("ana") != "" || s.AdminRole("") != "" {
		t.Fatal("removed")
	}
	s.Close()
	if s, err = Open(path); err != nil { // the migration doesn't bring a removed co-admin back
		t.Fatal(err)
	}
	if s.AdminRole("ana") != "" {
		t.Fatal("migrated twice")
	}
}

func TestImages(t *testing.T) {
	s, _ := fixture(t)
	if im, err := s.Image("logo"); err != nil || im != nil {
		t.Fatal("none yet", im, err)
	}
	must(t, s.SetImage("logo", "image/png", []byte{1, 2}, now))
	must(t, s.SetImage("logo", "image/webp", []byte{3}, now.Add(time.Minute)))
	im, err := s.Image("logo")
	must(t, err)
	if im.Type != "image/webp" || string(im.Data) != "\x03" || im.At != now.Add(time.Minute).Unix() || s.ImageAt("logo") != im.At {
		t.Fatalf("replaced: %+v", im)
	}
	must(t, s.DeleteImage("logo"))
	if s.ImageAt("logo") != 0 {
		t.Fatal("deleted")
	}
}

// A release can wait for a time: the results show once it has come and voting has closed; what shows is kept.
func TestScheduledRelease(t *testing.T) {
	s, c := fixture(t)
	gala := now.Add(3 * time.Hour)
	held, err := s.Release(0, c.SectionID, true, Reveal{Top: 3, Votes: true, Names: true, At: gala}, now)
	must(t, err)
	got, _ := s.Category(c.ID)
	if held != 0 || got.Released || !got.Reveal.At.Equal(gala) || got.Reveal.Top != 3 || !got.Reveal.Votes || !got.Reveal.Names || got.Reveal.Pct {
		t.Fatalf("scheduled: %d %+v", held, got)
	}
	if got.Visible(now.Add(2*time.Hour)) || !got.Visible(gala) {
		t.Fatal("visible from the gala on, not before")
	}
	if ran, _ := s.Purge(30, now.AddDate(0, 0, 31)); !ran {
		t.Fatal("a release that came counts for the purge")
	}
	// hiding clears the schedule
	s.Release(c.ID, 0, false, Reveal{}, now)
	if got, _ := s.Category(c.ID); got.Visible(gala) || !got.Reveal.At.IsZero() {
		t.Fatal("hidden", got)
	}
	// the gala before the end of voting: nothing shows until it closes
	late := &Category{SectionID: c.SectionID, TitleEN: "Late", From: now, To: now.Add(5 * time.Hour)}
	must(t, s.SaveCategory(late))
	if held, _ := s.Release(late.ID, 0, true, Reveal{At: gala}, now); held != 1 {
		t.Fatal("held: still open at the gala", held)
	}
	if got, _ := s.Category(late.ID); got.Visible(gala) || !got.Visible(now.Add(5*time.Hour)) {
		t.Fatal("shows once closed")
	}
}

func TestSectionWindow(t *testing.T) {
	s, c := fixture(t)
	other := &Category{SectionID: c.SectionID, TitleEN: "Other"}
	must(t, s.SaveCategory(other))
	from, to := now.Add(24*time.Hour), now.Add(48*time.Hour)
	must(t, s.SetSectionWindow(c.SectionID, from, to))
	for _, id := range []int64{c.ID, other.ID} {
		if got, _ := s.Category(id); !got.From.Equal(from) || !got.To.Equal(to) {
			t.Fatal("window", got)
		}
	}
}

// A database from before the release options gets their columns on open.
func TestNewColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s, err := Open(path)
	must(t, err)
	for _, c := range []string{"reveal_top", "show_votes", "show_names", "release_at"} {
		_, err := s.db.Exec(`ALTER TABLE categories DROP COLUMN ` + c)
		must(t, err)
	}
	s.Close()
	s, err = Open(path)
	must(t, err)
	defer s.Close()
	must(t, s.SaveSection(&Section{TitleEN: "S"}))
	c := &Category{SectionID: 1, TitleEN: "C"}
	must(t, s.SaveCategory(c))
	if got, err := s.Category(c.ID); err != nil || !got.Reveal.Names {
		t.Fatal("names shown by default", got, err)
	}
}

// A draft: kept and editable, never votable, and its window never sets the event's close.
func TestDraft(t *testing.T) {
	s, c := fixture(t)
	last := s.LastVoteTo()
	d := &Category{SectionID: c.SectionID, TitleEN: "D", From: now.Add(-time.Hour), To: now.Add(48 * time.Hour), Draft: true}
	must(t, s.SaveCategory(d))
	if got, err := s.Category(d.ID); err != nil || !got.Draft {
		t.Fatal("draft kept", got, err)
	}
	if err := s.Vote(d.ID, "ana", "student", "bob", now); !errors.Is(err, ErrNotOpen) {
		t.Error("a draft takes no vote:", err)
	}
	if !s.LastVoteTo().Equal(last) {
		t.Error("a draft's end is not the event's", s.LastVoteTo(), last)
	}
	d.Draft = false
	must(t, s.SaveCategory(d))
	must(t, s.Vote(d.ID, "ana", "student", "bob", now))
}

// VotesBy: who voted for whom in one category, for the admins only (the policy: nobody else ever sees voters).
func TestVotesBy(t *testing.T) {
	s, c := fixture(t)
	must(t, s.Vote(c.ID, "cai", "student", "bob", now))
	must(t, s.Vote(c.ID, "ana", "student", "bob", now))
	must(t, s.Vote(c.ID, "bob", "student", "ana", now))
	by, err := s.VotesBy(c.ID, true)
	must(t, err)
	if len(by) != 2 || strings.Join(by["bob"], ",") != "ana,cai" || strings.Join(by["ana"], ",") != "bob" {
		t.Fatal("voters by nominee, sorted", by)
	}
}

// A deleted category's vetoes go with it: a new category may reuse its id (INTEGER PRIMARY KEY) and must not inherit them.
func TestDeleteCategoryDropsVetoes(t *testing.T) {
	s, c := fixture(t)
	must(t, s.Veto(c.ID, "bob"))
	must(t, s.DeleteCategory(c.ID))
	n := &Category{SectionID: c.SectionID, TitleEN: "N", TitleES: "N", From: now.Add(-time.Hour), To: now.Add(time.Hour)}
	must(t, s.SaveCategory(n))
	if v, err := s.Vetoes(n.ID); err != nil || len(v) != 0 {
		t.Fatal("inherited vetoes", n.ID, c.ID, v, err)
	}
	must(t, s.Veto(n.ID, "bob")) // and through its section
	must(t, s.DeleteSection(n.SectionID))
	sec := &Section{TitleEN: "T", TitleES: "T"}
	must(t, s.SaveSection(sec))
	m := &Category{SectionID: sec.ID, TitleEN: "M", TitleES: "M"}
	must(t, s.SaveCategory(m))
	if v, _ := s.Vetoes(m.ID); m.ID != n.ID || len(v) != 0 {
		t.Fatal("inherited through the section", m.ID, n.ID, v)
	}
}

// A deploy restarts the server on the same file: Open again (schema and added columns) keeps everyone signed up, the
// added nominees and the categories, even with users of an older policy version.
func TestReopenKeepsPeople(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s, err := Open(path)
	must(t, err)
	must(t, s.SaveUser(User{ID: 900001, Login: "ana", Name: "Ana", Kind: "student", ConsentVersion: 1, ConsentAt: now, FirstSeen: now}))
	sec := &Section{TitleEN: "S", TitleES: "S"}
	must(t, s.SaveSection(sec))
	c := &Category{SectionID: sec.ID, TitleEN: "C", TitleES: "C", From: now.Add(-time.Hour), To: now.Add(time.Hour)}
	must(t, s.SaveCategory(c))
	must(t, s.AddNominee(c.ID, Person{"zoe", "Zoe"}))
	must(t, s.DropSessions(99, now))
	must(t, s.Close())
	s, err = Open(path)
	must(t, err)
	defer s.Close()
	if u, err := s.User("ana"); err != nil || u.FirstSeen.Unix() != now.Unix() {
		t.Fatal("ana kept", u, err)
	}
	ps, err := s.Candidates(*c, "")
	must(t, err)
	if got := logins(ps); len(got) != 2 || got[0] != "ana" || got[1] != "zoe" {
		t.Fatalf("both candidates kept: %v", got)
	}
}

// A staff-only category (owner, 2026-12-16): only staff who accepted StaffConsent are nominees, whoever votes.
func TestStaffOnly(t *testing.T) {
	s, c := fixture(t)
	must(t, s.SaveUser(User{ID: 900004, Login: "sam", Name: "sam name", Kind: "staff", ConsentVersion: StaffConsent, ConsentAt: now, FirstSeen: now}))
	c.StaffOnly = true
	must(t, s.SaveCategory(c))
	if got, _ := s.Category(c.ID); !got.StaffOnly {
		t.Fatal("kept")
	}
	ps, err := s.Candidates(*c, "ana")
	must(t, err)
	if l := logins(ps); len(l) != 1 || l[0] != "sam" {
		t.Fatalf("staff only: %v", l)
	}
	if err := s.Vote(c.ID, "ana", "student", "bob", now); !errors.Is(err, ErrNotCandidate) {
		t.Error("a student is no nominee here:", err)
	}
	must(t, s.Vote(c.ID, "ana", "student", "sam", now))
	must(t, s.AddNominee(c.ID, Person{Login: "boss42", Name: "Staff by hand"})) // the admin's own pick counts too
	if ps, _ := s.Candidates(*c, "ana"); len(ps) != 2 || ps[0].Login != "boss42" {
		t.Fatalf("the admin's nominees join: %v", logins(ps))
	}
}
