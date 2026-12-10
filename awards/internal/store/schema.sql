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
-- People credited on the site; co_admin (with a login) also opens the admin panel, but not settings nor this list.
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
