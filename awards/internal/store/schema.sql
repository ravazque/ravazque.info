-- Times are Unix seconds (UTC); 0 = not set.
CREATE TABLE IF NOT EXISTS users (
  id42 INTEGER PRIMARY KEY,
  login TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL,
  kind TEXT NOT NULL,
  consent_version INTEGER NOT NULL,
  consent_at INTEGER NOT NULL,
  first_seen INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  hash TEXT PRIMARY KEY, -- SHA-256 of the cookie's token: the database alone opens no session
  login TEXT NOT NULL,
  csrf TEXT NOT NULL,
  expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sections (
  id INTEGER PRIMARY KEY,
  title_en TEXT NOT NULL,
  title_es TEXT NOT NULL,
  position INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS categories (
  id INTEGER PRIMARY KEY,
  section_id INTEGER NOT NULL REFERENCES sections(id) ON DELETE CASCADE,
  title_en TEXT NOT NULL,
  title_es TEXT NOT NULL,
  desc_en TEXT NOT NULL DEFAULT '',
  desc_es TEXT NOT NULL DEFAULT '',
  position INTEGER NOT NULL DEFAULT 0,
  mode TEXT NOT NULL DEFAULT 'open' CHECK (mode IN ('open', 'list')),
  vote_from INTEGER NOT NULL DEFAULT 0,
  vote_to INTEGER NOT NULL DEFAULT 0,
  allow_change INTEGER NOT NULL DEFAULT 0,
  released INTEGER NOT NULL DEFAULT 0,
  show_pct INTEGER NOT NULL DEFAULT 0
);
-- Nominees the admin adds (the only ones in a 'list' category; added to the pool in an 'open' one).
CREATE TABLE IF NOT EXISTS nominees (
  category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  login TEXT NOT NULL,
  display_name TEXT NOT NULL,
  PRIMARY KEY (category_id, login)
);
-- category_id 0 = vetoed in every category.
CREATE TABLE IF NOT EXISTS vetoes (
  category_id INTEGER NOT NULL,
  login TEXT NOT NULL,
  PRIMARY KEY (category_id, login)
);
CREATE TABLE IF NOT EXISTS votes (
  category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  voter_login TEXT NOT NULL,
  nominee_login TEXT NOT NULL,
  voter_kind TEXT NOT NULL,
  at INTEGER NOT NULL,
  PRIMARY KEY (category_id, voter_login)
);
CREATE INDEX IF NOT EXISTS votes_nominee ON votes (category_id, nominee_login);
CREATE TABLE IF NOT EXISTS voter_checks (
  login TEXT PRIMARY KEY,
  kind_now TEXT NOT NULL,
  checked_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
-- People credited on the site; url holds their links, one https URL a line. co_admin is old: Open moves a flagged login into admins as a co_admin and clears it.
CREATE TABLE IF NOT EXISTS collaborators (
  id INTEGER PRIMARY KEY,
  login TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL,
  role_en TEXT NOT NULL DEFAULT '',
  role_es TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  position INTEGER NOT NULL DEFAULT 0,
  co_admin INTEGER NOT NULL DEFAULT 0
);
-- Who runs the panel besides AWARDS_ADMINS (the owners, who alone edit this list): admin = everything else, co_admin =
-- everything but the event's settings and the collaborators.
CREATE TABLE IF NOT EXISTS admins (
  login TEXT PRIMARY KEY,
  role TEXT NOT NULL CHECK (role IN ('admin', 'co_admin'))
);
INSERT OR IGNORE INTO admins (login, role) SELECT login, 'co_admin' FROM collaborators WHERE co_admin = 1 AND login <> '';
UPDATE collaborators SET co_admin = 0 WHERE co_admin = 1;
-- The landing's logo ("logo") and the collaborators' 42 photos ("collab:<id>"): the intra CDN serves photos only with
-- an API token, so they are kept here and served from /media/.
CREATE TABLE IF NOT EXISTS images (
  key TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  data BLOB NOT NULL,
  at INTEGER NOT NULL
);
-- every sign-in let in (owner, 2026-12-14): who came in and when, staff too; Delete my data and the purge take it
CREATE TABLE IF NOT EXISTS signins (
  login TEXT NOT NULL,
  kind TEXT NOT NULL,
  at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS signins_at ON signins (at);
-- a staff member's personal sign-in link (42 lets staff use only apps staff own and certify); the token only as its hash
CREATE TABLE IF NOT EXISTS invites (
  hash TEXT PRIMARY KEY,
  login TEXT NOT NULL,
  id42 INTEGER NOT NULL,
  name TEXT NOT NULL,
  expires INTEGER NOT NULL,
  used INTEGER NOT NULL DEFAULT 0,
  token TEXT NOT NULL DEFAULT '' -- kept so the owner's page shows the link until it is used or a day old
);
