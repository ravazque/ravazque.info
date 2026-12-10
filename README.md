# ravazque.info

Statistics for **42 Madrid Fundación Telefónica** students, built on the 42 API. Sign in with your 42 account and see your own history in
one place: the hours you logged and where you sat, every project and retry, your exams, every evaluation you gave and
received, the people you crossed paths with, your promo and your coalition. English and Spanish, light and dark, in
the 42 blue or your coalition's colour.

Live at **https://ravazque.info**. An independent project: not made, run or endorsed by 42 or 42 Madrid Fundación Telefónica.

The owner's public CV page (https://ravazque.github.io) and a page with a small 42 snapshot published from the app
(https://ravazque.github.io/ravazque/) live in their own repository,
[ravazque.github.io](https://github.com/ravazque/ravazque.github.io).

*<p align="left"> <c>Language selector for README.md ➜</c> <a href="docs/README.es.md">Español</a> · <b>English</b></p>*

## What you see

Eight pages in the band (Profile, Projects, Evaluations, Coalition, People, Logtime, 42 Madrid and your holy graph, on a page of its own). Every choice (period, filters, views) lives in the
address, so any view can be bookmarked or shared.

- **Profile**, the home page. A sign-in reads only a light summary (about ten requests): on top, 42 Madrid's evaluation
  points pool drawn as a piggy bank that fills (and bursts during a sale) and your logtime bonus as a ring; then a
  timetable of what comes for you and for 42 Madrid; *You and 42 Madrid*, each figure of yours beside the campus's last
  week; your milestones and the projects you validated. Your whole history (about 120 requests) is read only from its
  button; then come the card (photo, name, title, coalition, milestone, C or Python track, grade, groups), its four
  figures (your level and place among Madrid's students, your rank in your kickoff, wallet, correction points), three
  summary modules, your path on a timeline and the widgets you add from the picker at the bottom (none to begin with):
  add, remove, resize, drag and fold them; kept in your browser. **My holy graph** opens from Profile.
- **My holy graph** (from Profile): the C or Python Common Core and the Outer Core as the intra draws them, over the
  whole window, to drag and zoom: every project in its state (passed in the intra's blue, with a ring when over 100, in
  progress, failed, open, not yet open, or the other option taken), and a panel per project with your mark, each attempt
  and the negative flag that failed it, the XP and how the campus did on it. The switch shows your own graphs only: the
  Piscine's, if you did it, and your track's.
- **Projects**: your pace (time in the Cursus, XP per month, your promo by level), skills, every project and attempt
  in one register with its milestone (0 = Libft … 6, for the C and the Python Common Core; a project done in both
  tracks says which) and filters by status and milestone, projects of other cursus (Discovery, Reload…) apart, CSV
  export, exams, technical domains (each skill by its level on the skills radar's scale, or the intra's RNCP tags with a
  square per validated project and the XP they add up to, with a portfolio to preview or download) and your retries and
  validated projects over time.
- **42 Madrid**: one page with four tabs, 42 Madrid from a weekly count. *Summary*: last week in six
  figures (evaluations and per student, projects passed and failed, exams, Outstandings and negative flags, black holes),
  the twelve weeks before, the evaluation points pool (how full, when it fills, its sales: an estimate), the four
  coalitions' standing (live, every 15 minutes), who is here and each start year: where it stands today, how many were
  still here 3, 6, 12 and 18 months after starting and the average level of those still here. *Exams*: every exam of the C and Python
  tracks (signed up, passed, sittings failed, passed the first time, in which sitting, median days, and you) and the
  Piscine's (your Projects page shows each exam of yours beside 42 Madrid's too). *Cursus*: how far each track gets, every project as a donut (passed, passed with three Outstandings,
  failed, out of days, frozen or closed; an open attempt on the Common Core is on it, frozen or lost to the black hole,
  on the Outer Core on it, on it by an Alumni who can still do it, closed or lost; its tip gives the shares first, then the failed attempts by flag, then how they
  passed), the Outer Core by groups with a search, why attempts fail (negative flags left of one axis, the rest right
  of it). *Piscine*: who got in and every day, rush and exam. Every tip says how its figure counts. A project's
  figures are exact, with the logins of any 1 to 4 people they cover; any other figure under 5 people reads "< 5", except
  retention, exact for a start month of 5 or more.
- **Evaluations**: what you give back (hours, people, rating, how many ended below 50, Outstanding both ways, by the
  other person's milestone), received and given over time, when they happen (weekday × hour, duration, how far
  ahead they were booked), your feedback (as a student, only the Cursus counts; Discovery
  piscines are set apart; 42's automatic feedback is named as such and left out of the averages), correction points, cancelled evaluations (the ones of your projects you cancelled, with the
  project they were when it can be told; the ones your corrector cancelled; the ones you were to give and cancelled; the times your
  corrector didn't come), the projects you corrected and the full evaluation log: search and filters by flag (absences
  too), the project's milestone, project and seat (not logged, logged in late, by cluster), who marked whom absent, how
  late the evaluated side logged in (an estimate: 3 minutes or less don't count), and a team's leader with the rest one
  click away.
- **Coalition**: the coalitions of Madrid, refreshed every quarter of an hour, and every point you gave yours, the
  logtime bonus in detail with every bonus so far, your points by source (every source, at nothing too) and per month by
  source (hover a month for its parts). Deductions read as TIGs.
- **People**: who evaluated you most, everyone you met (or only your teammates, their projects on one line with the rest
  one click away), your connections grouped by where
  they are today and your circle. Accounts that 42 erased are a group of their own in your circle, named "Deleted" and
  never by their old id, are left out of the connections (a note says how many) and read "Deleted account" in tables; staff get a group of their own. A login in a table or list opens that student's page
  on acerezo.top, another independent site, in a new tab.
- **Logtime**: your rhythm (streak, active weeks, your day hour by hour), the seat plan with every computer you used
  (computers outside the clusters noted apart), days and hours (the first year in full, your first day marked), the
  sessions log, where evaluations happen (the ones you received or gave, by cluster, with the other side's cluster for
  the last 60 days). Sessions on other campuses count as time but stay off Madrid's seats and clusters.

Things worth trying:

- The **period switch**: everything, the Cursus only, or the C Piscine only.
- The **star** by every section's title: starred sections gather in the star menu of the band, one click away (a new
  profile starts with none).
- **Refresh** your data once an hour; the extraction runs in the background with the progress in the band. The copy
  the server keeps draws the page at once when you come back, and one over a day old is refreshed by itself.
- The **enlarge** button by a chart that shares its row opens it large.
- **Settings** (the gear): accent (the default 42 blue or your coalition's colour, adjusted for contrast in both
  themes), theme (system, light or dark), period and language.
- **Delete my data**: removes everything the server holds about you, at once, and what this browser keeps.

Some figures are inferences, and the app says so where they appear: the logtime bonus rule (inferred from the
awards: the intra does not publish it, checked against 11 students over 12 days; sessions on two computers at once
count twice there, while logged time merges them as the intra does), the alumni date, XP per domain, the
seats and lateness worked out from login sessions, and which cancelled evaluations you cancelled yourself (with the
project they were when it can be told: one handed in and waiting for its evaluations then, else the one you booked again
within two hours; "–" otherwise). 42 deletes a cancelled evaluation, so those are read from your correction points; when the
student you were to evaluate cancels, nothing is written on your side and it can't be counted.

<details>
<summary>Screenshots (Test profile, not a real student; dark mode)</summary>
<br>

<p align="center">
  <a href="docs/images/landing-en.png"><img src="docs/images/landing-en.png" width="49%" alt="Landing"></a>
  <a href="docs/images/profile-en.png"><img src="docs/images/profile-en.png" width="49%" alt="Profile"></a>
</p>

<p align="center">
  <a href="docs/images/projects-en.png"><img src="docs/images/projects-en.png" width="49%" alt="Projects"></a>
  <a href="docs/images/people-en.png"><img src="docs/images/people-en.png" width="49%" alt="People: connections"></a>
</p>

<p align="center">
  <a href="docs/images/campus-en.png"><img src="docs/images/campus-en.png" width="49%" alt="Campus: days and hours"></a>
  <a href="docs/images/evaluations-en.png"><img src="docs/images/evaluations-en.png" width="49%" alt="Evaluations over time"></a>
</p>

</details>

## Who can sign in

Students, transcenders and alumni whose main campus is 42 Madrid Fundación Telefónica. Staff, pisciners, blackholed and frozen accounts see
a page with the reason. Access is checked again on every refresh.

## Your data

- **No database.** Your report is kept on the server's disk, encrypted (AES-GCM, a key derived from `SESSION_SECRET`,
  in a file named by a keyed hash), for 7 days after its last use, and in memory for the hour; nothing stays in your
  browser.
- Your 42 token is used once to know who you are and then dropped; tokens never reach the browser.
- About other students the app keeps only login, name, group (milestone, alumni, blackholed…) and whether they are
  staff and, for your evaluations of the last 60 days, the seat the other side used (and how late the students you
  evaluated logged in). Of the feedback you received, only yours.
- Besides the reports, the server writes the consent record (a keyed hash of your 42 id, the policy version and the
  date, kept for two years), the visits record for the owner's operations page (your login with your first and last
  sign-in, gone with *Delete my data* or two years after your last sign-in), the campus count and the holy graph the
  owner drew.
- *Delete my data* removes your report (memory and disk), cancels a pending refresh and clears what this browser keeps.
- **Campus statistics** (42 Madrid, signed-in users only): once a week (Monday, 04:00 Madrid) the server reads the Cursus
  students and the C Piscine candidates of 42 Madrid and keeps totals per project, cohort, Piscine and week (the
  Piscine is read again only when one ends, six weeks later for its admissions, when someone new is left out, and at
  least every eight weeks). Every figure of a project is exact, and one that 1 to 4 people share, in a project of any
  size (an outcome, or a reason attempts failed for, a negative flag included), shows their logins beside it, so how each
  did can often be told, as the intra shows it; any other figure under 5 people reads "< 5". The site is closed to everyone but the owner while it
  counts. Students in `OPTOUT_LOGINS` are left out of it. After it, with the site open, it reads each Cursus student's
  correction point history to estimate the evaluation points pool, keeping only daily totals.
- **Light summary**: a sign-in, and a visit over an hour after the last read, reads about ten requests of your own data
  for Profile, kept in the server's memory for two hours; your whole history only from its button.
- Students who ask to be left out appear as "Hidden N", with no name, photo or seat, in everyone's reports (`OPTOUT_LOGINS`):
  the number only tells people apart within that report, and their login goes from team names and comments too.
- For your place in Madrid, the server reads every Madrid Cursus student's level once an hour and keeps only the numbers, in memory: no login, name or id.
- A login link to acerezo.top sends that login to that site only when you click it, without saying which page you came from.
- The server runs on Amazon Web Services in the EU (Stockholm) and is reached through Cloudflare.

The full policy is on the Privacy page of the app. Security issues: see [SECURITY.md](SECURITY.md).

## Stack

- **Server**: Go 1.27, standard library only. One binary with the 42 API client and extraction (`server/api42/`), the
  analysis and the curriculum rules (`server/core/`) and the web server: sign-in with 42 OAuth2, a JSON API, an
  in-process job queue and an in-memory store with expiry (`server/internal/`).
- **Browser app**: Vue 3.5, Vue Router 5 and TypeScript 5.9, built with Vite 8 and embedded in the binary
  (`web/`). The charts are its own SVG and HTML, no chart library.
- **Serving**: Docker Compose, Caddy 2.11 (HTTPS, headers, compression) and, in production, a Cloudflare tunnel. The
  image is built in stages (Node 26 → Go 1.27 → distroless) and runs as a non-root user; every base image is pinned by
  digest.
- **Tests**: Go's `testing` and Vitest 5.

## Build and run

```
make                 # list the commands
make certs           # HTTPS certificates for https://localhost (mkcert if present, else openssl)
make dev             # build, start and open https://localhost in Chrome with no saved profiles (real 42 sign-in only)
make dev-build       # dev plus the synthetic test profiles
make dev-real        # dev-build plus the real profiles of DEV_REAL_LOGINS (fetched once, ~120 requests each)
make dev-live        # dev-real plus editing live: opens the browser app from web/src at http://localhost:5173 in Chrome
make dev-logs        # follow dev's logs
                     # every dev level attaches to a dev already up, unless the code, settings or level changed; make dev-down lowers a level
make dev-down        # stop dev (saved reports stay)
make test            # Go tests, type check, Vitest and tools/update.sh's tests
make holygraph       # rebuild the holy graph's data from the API's project catalog (14 requests)
make update          # update base images, npm packages and Actions (patch and minor), then make test; every dev level lists what is out of date
make production      # build and start https://ravazque.info through the Cloudflare tunnel; says when 42 Madrid's count is missing
make production-down # stop production (the consent log stays in its volume)
make logs            # follow production's logs
make snapshot        # the site's data/42.json from the saved report: what the publish button would send
make site-sync       # the site's ui.css and fonts.css from this app's look (the site checked out in ../ravazque.github.io)
make clean           # dev-down and generated files
make fclean          # clean, dev's image, volumes and saved reports, and web/node_modules
make re              # fclean and dev-build
```

`clean`, `fclean`, `re` and `test` never touch production: only `make production`, `make production-down` and
`make logs` do.

Requirements: Docker with the Compose plugin, `make`, and `mkcert` or `openssl`. Go 1.27, Node 26 and Python 3.12 only
for `make test` and the dev tools.

### First run

1. Register a 42 application at https://profile.intra.42.fr/oauth/applications (scope `public`) with both redirect
   URIs, `https://ravazque.info/auth/callback` and `https://localhost/auth/callback`: it signs users in on both. Up to
   two more are optional and only add request budget.
2. Run `make`: it copies `.env.example` to `.env`. Fill it (below) and keep it private (`chmod 600 .env`).
3. `make certs`, then `make dev-build`: https://localhost opens in Chrome.

### Configuration

Everything lives in one `.env`, never committed. `.env.example` explains each value:

```
FT_UID, FT_SECRET            # 42 app that signs users in, production and dev; also answers requests
FT_SECRET_NEXT               # optional: its rotated secret, tried when 42 refuses FT_SECRET, then used first
FT_UID_2, FT_SECRET_2        # optional: more request budget, never signs anyone in
FT_UID_3, FT_SECRET_3        # optional: more request budget, never signs anyone in
FT_SECRET_2_NEXT, _3_NEXT    # optional: the rotated secrets of those two apps
SESSION_SECRET               # openssl rand -hex 32
CONTROLLER_NAME              # data controller named by the privacy policy
CONTACT_EMAIL                # contact for privacy requests (About and Privacy pages)
TUNNEL_TOKEN                 # production: the Cloudflare tunnel's token
DEV_REAL_LOGINS              # dev: 42 logins (comma-separated) whose real reports make dev-real serves
OPTOUT_LOGINS                # optional: logins shown as "Hidden"
CAMPUS_RESERVE               # optional: devtools campus/pool, requests per app and hour left for sign-ins (400)
VISITORS_SEED                # optional, once: logins that came before the visits record (taken while it has no file)
ISSUES_URL                   # optional: "Report an issue" link
OWNER_LOGIN, GITHUB_TOKEN,   # optional: the publish button (hidden unless OWNER_LOGIN,
GITHUB_REPO, GITHUB_BRANCH   #   GITHUB_TOKEN and GITHUB_REPO are set)
```

## Modes

- **Dev** (`make dev-build`, https://localhost) signs in with the same 42 app as production. The landing also offers
  eleven **Test** profiles (a new student, one halfway through the Common Core, an Outer Core transcender, an alumni, a
  Python-track student, a Python-track transcender, a student who moved from C to Python, two to check the side tables
  and lists, one with very little, which fills them with templates, and one with a lot, which makes them scroll, one
  two days past the kickoff with nothing after the Piscine, and one with everything: every seat of the clusters and a
  hundred recent evaluations): synthetic data moved to
  today's date, never real people, never able to publish or refresh. `make dev-real` adds **Real · login** for the
  logins in `DEV_REAL_LOGINS`, saved in `web/preview/` (local only). A code change needs `make dev-build` again; `make dev-live` shows the
  browser app's changes at once, `ui.json` and `colors.json` too (the server's code still needs the rebuild). Dev also
  has the owner's holy graph editor (`/app/holygraph/edit`): move, size and shape every project, draw its lines, group the
  Outer Core; it saves on the server and production takes it from Server stats' import, as it takes a campus count made
  in dev.
- **Production** (`make production`, https://ravazque.info) is served through a named
  Cloudflare tunnel (Zero Trust → Networks → Tunnels: a Docker connector whose public hostname points to
  `http://caddy:8080`; its token goes in `TUNNEL_TOKEN`). Dev and production are separate Compose projects and can run
  side by side. It runs on one machine, today an AWS EC2 in Stockholm.

### Updating production

On the machine that serves it:

```
git pull --rebase    # the new code (and anything the publish button committed)
make production-down # optional: stops the containers; the volumes (the consent log) stay
make production      # rebuilds the image from the code you have and starts it again
```

`make production` alone also works: it rebuilds and replaces only what changed, with a few seconds offline. Never
add `-v` to a `down` by hand: that deletes the volumes, consent log included. What a restart clears is the memory:
everyone signs in again, and their reports come back from the server's disk, encrypted (they open while
`SESSION_SECRET` stays the same). Data that a new version adds to the report appears after each person's next
refresh.

When the production volume holds no 42 Madrid count (`/data/campus.json`), `make production` says so before it starts:
what a count at start-up costs, and how to bring one from make dev instead (Server stats > *Download the count* there,
then *Import a count…* in production, or the file copied into the volume). It asks whether to count now; otherwise the
server waits for Monday's count (`CAMPUS_WAIT`).

### The 42 API budget

Each 42 app may make 2 requests per second and 1200 per hour, shared by every user, so the app is careful with it:

- one refresh per user per hour, one at a time;
- lists fetched in batches of 100 and independent lists fetched together;
- requests spread over all configured apps.

A full refresh takes about 120 requests and 40 seconds with three apps, and every refresh logs its request count.
When the hourly budget runs low, the job waits for the next hour. Madrid's levels (your place on Profile) cost about 26
requests once an hour, shared by everyone, and how many are on campus about 4 more. The weekly campus
count takes about 1,800 requests for the Cursus, plus 2 to ask whether a Piscine changed and, only then, about 2,700
for the Piscine (measured on 2026-12-02: 4,476 requests and 1 h 48 min with both), then about 2,550 for the evaluation
points pool (about an hour, with the site open), at one request per second per app, leaving 400 an hour for people signing in (60 while the site is closed for it).

## The public site and its workflow

The CV site is a static page in its own repository,
[ravazque.github.io](https://github.com/ravazque/ravazque.github.io): the owner's CV (`cv.json`, edited by hand, EN/ES)
and a 42 snapshot (`data/42.json`). The **Publish** button in the app (owner only, also in production) writes that
snapshot and commits it to that repository's `main` through the GitHub API. The snapshot is a field-by-field whitelist: level, cursus state, validated projects,
evaluation counts, coalition and top skills. It never includes contact data, seats, hours, ids, tokens, photos or
anything about other students.

Setup:

1. Create a fine-grained token at https://github.com/settings/personal-access-tokens with access to the site's
   repository only and **Contents: Read and write**. Put it in `GITHUB_TOKEN`, with `GITHUB_REPO=<owner>/<owner>.github.io`
   and `OWNER_LOGIN`. A leaked token can only change the CV site, never this code.
2. The site's look follows the app's: `make site-sync` writes its `ui.css` and `fonts.css` into the site's checkout
   (`SITE_DIR`, by default `../ravazque.github.io`); commit them there. `accent.js` and the controls are kept in step by
   hand.
3. Since the button commits to the site's `main`, run `git pull --rebase` there before pushing local work.

## Awards

Peer-voted awards for 42 Madrid: a separate small app in `awards/` (Go, SQLite, pages rendered on the server) at
https://awards.ravazque.info, with its own Compose project, Cloudflare tunnel and privacy policy (its Privacy page).
Students, transcenders and alumni sign in with 42; signing in accepts that policy and makes you a nominee (staff never).
The admin sets sections and categories, each with its own voting window, everyone or chosen nominees, and people left
out; one vote per category (changeable while it is open if the category allows it), never for yourself; staff can look
but not vote. The admin releases results per category or section, ranking alone or with percentages, and only once
that category's voting has closed. Votes are not secret from the admin, who can also compare voters' states then and now
through the 42 API (counts only). `AWARDS_RETENTION_DAYS` (90) days after the last release, voters are made anonymous
and accounts deleted.

The admins in `AWARDS_ADMINS` also set, from the panel, the event's name and announcement in both languages, when it
opens and ends (the landing counts down to either), and the collaborators credited on the landing; a collaborator with a
login can be a co-admin, who runs the panel but not those two sections. ravazque.info shows a one-line notice with the
countdown while the admin has it on: its server reads the awards' public `/announce.json` every 15 minutes (`AWARDS_URL`).

```
make awards-dev        # http://localhost:8090 in dev mode: dev-admin, dev-student and dev-staff enter without 42 (synthetic data)
make awards-dev-reset  # drop the dev database and start again
make awards-test       # go vet and go test -race of awards/
make awards-production # https://awards.ravazque.info through its own tunnel (AWARDS_TUNNEL_TOKEN)
make awards-down       # stop dev and production (the votes stay in the awards volume)
make awards-logs       # follow production's logs
```

Its settings live in the same `.env`: `AWARDS_NAME`, `AWARDS_ADMINS`, `AWARDS_FT_UID`, `AWARDS_FT_SECRET` (and
`AWARDS_FT_SECRET_NEXT`), `AWARDS_TUNNEL_TOKEN`, `AWARDS_RETENTION_DAYS`, and ravazque.info's `AWARDS_URL`; `.env.example`
explains each.

## CI/CD

Every pull request and every push to `main` runs `.github/workflows/ci.yml`:

- `go`: vet, tests with the race detector and govulncheck, of the server and of the awards;
- `web`: type check, tests, build and `npm audit` of the browser app;
- `image`: the Docker image builds;
- `secrets`: gitleaks over the whole history, plus a guard that no private file (`.env`, build output, local folders)
  is tracked.

`main` is protected: all four checks must pass, and force-push and deletion are blocked. CodeQL scans Go, TypeScript and the workflows, and Dependabot alerts
report vulnerable dependencies. Updates are applied by hand with `make update` (`tools/update.sh`): image digests,
cloudflared, npm packages and Actions to the newest patch or minor version, then `make test`; newer major versions
are only listed. Every `make dev*` lists what is out of date (asked at most once a day). Actions are pinned to commit
SHAs.

The web app itself is not deployed by CI: production runs on one machine (today an AWS EC2) and is updated there with
`make production`.

## Tests

`make test` runs everything:

- the Go tests next to their code in `server/`. The analysis is checked against saved golden files, key order
  included;
- the browser app's tests in `web/src/` (Vitest), which also check that every text key exists in both languages;
- `tools/update.sh selftest`, the update script's own checks.

Fixtures are anonymised or synthetic.

## Customising

- `server/core/data/colors.json`: the site's colours, light and dark. First the ones changed one at a time by a plain
  name (piscine, common-core, outer-core, alumni, frozen, black-hole, ok, outstanding, fail), each saying who or what it
  marks, then the rest; VS Code shows a colour picker beside each value (`colors.schema.json`).
- `server/core/data/ui.json`: the neutral colours, type, spacing, breakpoints and panel layout; with `colors.json`,
  served as `/ui.css`.
- `web/src/styles/spacing.css`: every distance and line of each page, section by section, to tune by hand (negative
  values bring things closer).
- `web/src/styles/zoom.css`: the panel that opens a chart large (width, height, position, padding, the chart's
  height, how dark the page behind gets).
- `server/core/data/i18n/{en,es}.json`: every text; both files must have the same keys.
- `server/core/data/tracks.json`: which Common Core milestone each project belongs to, for the C and the Python
  tracks. Any other 42cursus project counts as Outer Core.
- `server/core/data/skills.json` (skill order) and `rncp.json` (the projects behind each RNCP tag).
- `server/core/data/holygraph.json`: the holy graph's structure, built by `tools/holygraph/build.py` (`make holygraph`);
  the owner's editor in dev draws over it.

## License

[AGPL-3.0](LICENSE). If you run a modified version as a network service, you must offer its source to its users.
