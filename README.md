# ravazque.info

[![CI](https://github.com/ravazque/ravazque.info/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ravazque/ravazque.info/actions/workflows/ci.yml)

Statistics for **42 Madrid Fundación Telefónica** students, built on the 42 API. Sign in with your 42 account and see your own history in
one place: the hours you logged and where you sat, every project and retry, your exams, every evaluation you gave and
received, the people you crossed paths with, your promo and your coalition. English and Spanish, light and dark, in
the 42 blue or your coalition's colour.

Live at **https://ravazque.info**. An independent project: not made, run or endorsed by 42 or 42 Madrid Fundación Telefónica.

The owner's public CV page (https://ravazque.github.io) and a page with a small 42 snapshot published from the app
(https://ravazque.github.io/ravazque/) live in their own repository,
[ravazque.github.io](https://github.com/ravazque/ravazque.github.io).

*<p align="left"> <sub>Language selector for README.md ➜</sub> <a href="docs/README.es.md">Español</a> · <b>English</b></p>*

## What you see

Seven pages in the band: Profile, Projects, Evaluations, Coalition, People, Logtime and 42 Madrid; your holy graph opens from Profile. Every choice (period, filters, views) lives in the
address, so any view can be bookmarked or shared.

- **Profile**, the home page. The first sign-in reads your whole history (about 120 requests, under a minute); then
  the card (photo, name, title, coalition, milestone, C or Python track, grade, groups), its four figures (your level
  and place among Madrid's students, your rank in your kickoff, wallet, correction points), three summary modules,
  your path on a timeline and your widgets: a new profile starts with a few (pace, community, rhythm, logtime bonus,
  the evaluation log, cancelled evaluations, feedback, where evaluations happen); add more from the picker at the
  bottom, remove, resize, drag and fold them; kept in your browser.
- **Projects**: your pace (time in the Cursus, XP per month, your promo by level), skills, every project and attempt
  in one register with its milestone (0 = Libft … 6, for the C and the Python Common Core; a project done in both
  tracks says which) and filters by status and milestone, projects of other cursus (Discovery, Reload…) apart, CSV
  export, time on projects (each attempt of a project you failed once and of every exam, its mark and its days, as a
  list or a chart), technical domains (each skill by its level on the skills radar's scale, or the intra's RNCP tags with a
  square per validated project and the XP they add up to, with a portfolio to preview or download) and your retries and
  validated projects over time.
- **Holy graph**: your holy graph over the whole window, from Profile's button: each project in its state (passed, in
  progress, failed, open or why it is not open yet), a panel per project with each failed attempt's negative flag and
  42 Madrid's figures for it; zoom and pan; only your own graphs (the Piscine if you did it, your track).
- **42 Madrid**: every Cursus project of 42 Madrid from a weekly count: milestone by milestone, each project as a
  donut (passed, passed with three Outstandings, failed, out of days, frozen or closed; an open attempt on the Common
  Core is on it, frozen or lost to the black hole, on the Outer Core on it, on it by an Alumni who can still do it,
  closed or lost; its tip gives the shares first, then the failed attempts by flag, then how they passed), for the C
  or the Python track; the Outer Core by groups with a search; why attempts fail (negative flags left of one axis, the
  rest right of it). A project's figures are exact; one only 1 to 4 people handed in names them as who did it,
  never how each did.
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
  <a href="docs/images/campus-en.png"><img src="docs/images/campus-en.png" width="49%" alt="Logtime: days and hours"></a>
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
  sign-in, gone with *Delete my data* or two years after your last sign-in), and the campus count.
- *Delete my data* removes your report (memory and disk), cancels a pending refresh and clears what this browser keeps.
- **Campus statistics** (42 Madrid, signed-in users only): once a week (Monday, 04:00 Madrid) the server reads the Cursus
  students of 42 Madrid and keeps totals per project and week. Every figure of a project is exact, and a project only
  1 to 4 people handed in an attempt of shows their logins as who did it, never how each did (though with so few people the
  figures can sometimes tell it); any other figure under 5 people reads "< 5". The site is closed to everyone but the owner while it
  counts. Students in `OPTOUT_LOGINS` are left out of it.
- **In memoriam** (memoriam.ravazque.info) lists the students whose Cursus ended unfinished, for those this site lets in: see
  [Memoriam](#memoriam).
- Students who ask to be left out appear as "Hidden N", with no name, photo or seat, in everyone's reports (`OPTOUT_LOGINS`):
  the number only tells people apart within that report, and their login goes from team names and comments too.
- For your place in Madrid, the server reads every Madrid Cursus student's level once an hour and keeps only the numbers, in memory: no login, name or id.
- A login link to acerezo.top sends that login to that site only when you click it, without saying which page you came from.
- The server runs on Amazon Web Services in the EU (Stockholm) and is reached through Cloudflare.

The full policy is on the Privacy page of the app. Security issues: see [SECURITY.md](SECURITY.md).

## Stack

- **Server**: Go 1.27, standard library only. One binary with the 42 API client and extraction (`ravazque/server/api42/`), the
  analysis and the curriculum rules (`ravazque/server/core/`) and the web server: sign-in with 42 OAuth2, a JSON API, an
  in-process job queue and an in-memory store with expiry (`ravazque/server/internal/`).
- **Browser app**: Vue 3.5, Vue Router 5 and TypeScript 5.9, built with Vite 8 and embedded in the binary
  (`ravazque/web/`). The charts are its own SVG and HTML, no chart library.
- **Serving**: Docker Compose, Caddy 2.11 (HTTPS, headers, compression) and, in production, a Cloudflare tunnel. The
  image is built in stages (Node 26 → Go 1.27 → distroless) and runs as a non-root user; every base image is pinned by
  digest.
- **Tests**: Go's `testing` and Vitest 5.

## Build and run

One folder per site; every command runs from the root:

```
ravazque/   https://ravazque.info: server/ (Go), web/ (Vue), Dockerfile, compose files, Makefile, .env
awards/     https://awards.ravazque.info: the same, with its own 42 application, tunnel and .env
memoriam/   https://memoriam.ravazque.info: signs in with ravazque.info's application, so it reads ravazque/.env
tools/      scripts shared by the three · docs/ · .github/ (CI)
```

Three webs, the same commands: `make <command>` is ravazque.info, `make awards-<command>` and `make memoriam-<command>` the
other two, and `make all-<command>` the three at once. `make` lists them.

```
            dev                                     production (branch main only)
start       make dev         (live: make dev-live)  make production
stop        make dev-down                           make production-down
logs        make dev-logs                           make production-logs
what runs   make ps

make test    # every test (make awards-test… for one)
make clean   # stop dev, delete what the build made
make fclean  # clean, and dev's image, test databases and downloaded users; the holy graph and the 42 counts stay
make re      # fclean and start again
make update  # base images, npm packages and Actions (patch and minor), then the tests
```

| | dev | live, every saved change shows |
|---|---|---|
| ravazque.info | https://localhost | http://localhost:5173 |
| awards | http://localhost:8090 (dev-admin, dev-student, dev-staff, synthetic data) | http://localhost:8091 |
| memoriam | http://localhost:8093 (real list from 42, "dev: entrar sin 42") | http://localhost:8092 |

Only ravazque.info has these:

```
make dev-build           # dev plus the synthetic test profiles
make dev-real            # dev-build plus the real profiles of DEV_REAL_LOGINS (fetched once, ~120 requests each)
make certs               # HTTPS certificates for https://localhost (mkcert if present, else openssl)
make holygraph           # rebuild the holy graph's data from the API's project catalogue (14 requests)
make production-recount  # count 42 Madrid again now (~1,800 requests; closed to all but the owner up to an hour)
make preview             # web/preview/data.json from a real extraction, for make snapshot (UID=<42 user id>, ~120 requests)
make snapshot            # the .io's data/42.json from that report: what the publish button would send
make site-sync           # the .io's ui.css and fonts.css from this app's look (checked out in ../ravazque.github.io)
```

`make dev-live` serves dev-real's profiles. Every dev level attaches to a dev already up unless the code, settings or level
changed. **Another branch** beside this one: `make dev-live BRANCH=<branch>` (also dev, dev-build, dev-real, dev-down, and
awards-dev-live and memoriam-dev-live), on its own worktree and ports; `make branches` lists them and
`make fclean BRANCH=<branch>` removes one, never the branch itself. Only the production commands touch production.

Requirements: Docker with the Compose plugin, `make`, and `mkcert` or `openssl`. Go 1.27, Node 26 and Python 3.12 only
for `make test` and the dev tools.

### First run

1. Register a 42 application at https://profile.intra.42.fr/oauth/applications (scope `public`) with both redirect
   URIs, `https://ravazque.info/auth/callback` and `https://localhost/auth/callback`: it signs users in on both (memoriam
   adds `https://memoriam.ravazque.info/auth/callback` and, to sign in with 42 on its local versions, `http://localhost:8093/auth/callback` and
   `http://localhost:8092/auth/callback`). Up to
   two more are optional and only add request budget.
2. Run `make dev`: it copies `ravazque/.env.example` to `ravazque/.env`. Fill it (below) and keep it private (mode 600).
3. `make certs`, then `make dev-build`: https://localhost opens in Chrome.

### Configuration

One `.env` per 42 application, never committed, each with its `.env.example` beside it: `ravazque/.env` (this site and
memoriam, which signs in with the same app) and `awards/.env` (the awards). `ravazque/.env.example` explains each value:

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
  logins in `DEV_REAL_LOGINS`, saved in `ravazque/web/preview/` (local only). A code change needs `make dev-build` again; `make dev-live` shows the
  browser app's changes at once, `ui.json` and `colors.json` too (the server's code still needs the rebuild). Production takes
  a campus count made in dev from Server stats' import.
- **Production** (`make production`, https://ravazque.info) is served through a named
  Cloudflare tunnel (Zero Trust → Networks → Tunnels: a Docker connector whose public hostname points to
  `http://caddy:8080`; its token goes in `TUNNEL_TOKEN`). Dev and production are separate Compose projects and can run
  side by side. It runs on one machine, today an AWS EC2 in Stockholm.

### Updating production

On the machine that serves it:

```
git pull --ff-only   # main, the only branch it runs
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
requests once an hour, shared by everyone. The weekly campus count takes about 1,800 requests (the Cursus
alone), at one request per second per app, leaving 400 an hour for people signing in (60 while the site is closed for it).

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
Students, transcenders, alumni and staff sign in with 42; signing in accepts that policy and makes you a nominee.
The admin sets sections and categories, each with its own voting window, everyone or chosen nominees, and people left
out; one vote per category (changeable while it is open if the category allows it), never for yourself. The admin releases results per category or section, the winner, the podium or the whole ranking, with
percentages, vote counts and display names if chosen, and only once that category's voting has closed. Votes are not secret from the admin, who can also compare voters' states then and now
through the 42 API (counts only). `AWARDS_RETENTION_DAYS` (90) days after the last release, once every category that is not a
draft has been released, voters are made anonymous and accounts deleted.

The admins in `AWARDS_ADMINS` also set, from the panel, the event's name and announcement in both languages, when it
opens and ends (the landing counts down to either, then up from the end, and its button leads to the results once they are out), and the collaborators credited on the landing; a collaborator with a
login can be a co-admin, who runs the panel but not those two sections. ravazque.info shows a one-line notice with the
countdown while the admin has it on: its server reads the awards' public `/announce.json` every 15 minutes (`AWARDS_URL`).

Its settings live in `awards/.env`: `AWARDS_NAME`, `AWARDS_ADMINS`, `AWARDS_FT_UID`, `AWARDS_FT_SECRET` (and
`AWARDS_FT_SECRET_NEXT`), `AWARDS_TUNNEL_TOKEN`, `AWARDS_RETENTION_DAYS`, `AWARDS_STAFF_VOTES_KEY`,
`CONTROLLER_NAME` and `CONTACT_EMAIL`; `awards/.env.example` explains each. ravazque.info's own `AWARDS_URL` is in `ravazque/.env`.

## Memoriam

42 Madrid's students the black hole took, as an opening crawl, at https://memoriam.ravazque.info: a separate small app
in `memoriam/` (Go, no database). Signing in uses ravazque.info's 42 app and its access rule; nothing about visitors is
stored (a signed cookie holds the login). Once a day it reads 42 Madrid's Cursus (~30 requests) and keeps who fell in
the black hole by states (the Cursus ended and the account closed, neither Alumni nor Transcender; never
`blackholed_at`), with their name and first surname, login, kickoff and end day; photos are read from the intra after
every read, one every two seconds, and kept while their owner is on the list. `OPTOUT_LOGINS` leaves people out (photo
included, once memoriam restarts). Its own Privacy page and ravazque.info's say all this. The last 12 months by default, everyone,
one kickoff or a search, in columns; a speed control, drag and wheel that glide; Spanish by default, English on request.
It is served by ravazque.info's own tunnel (public hostname `memoriam.ravazque.info` -> `http://memoriam:8000`).

## CI/CD

Every pull request and every push to `main` runs `.github/workflows/ci.yml`:

- `go`: vet, tests with the race detector and govulncheck, of the server, the awards and memoriam, and the Makefiles' checks;
- `web`: type check, tests, build and `npm audit` of the browser app;
- `image`: the three Docker images build;
- `secrets`: gitleaks over the whole history, plus a guard that no private file (`.env`, build output, local folders)
  is tracked.

`main` is protected: all four checks must pass, and force-push and deletion are blocked. CodeQL scans Go, TypeScript and the workflows, and Dependabot alerts
report vulnerable dependencies. Updates are applied by hand with `make update` (`tools/update.sh`): image digests,
cloudflared, npm packages and Actions to the newest patch or minor version, then `make test`; newer major versions
are only listed. Every `make dev*` lists what is out of date (asked at most once a day). Actions are pinned to commit
SHAs.

The web app itself is not deployed by CI: production runs on one machine (today an AWS EC2) and is updated there with
`make production`, `make awards-production` and `make memoriam-production` (or `make all-production`).

**Branches.** `develop` is where work happens and it always exists, even when it equals `main`; short branches are optional
and end in it. `main` is the only one the server pulls, and `make production` refuses any other. It only moves forward to a
`develop` whose CI is green:

```
git push origin develop && gh pr create --base main --head develop --fill   # CI runs on the pull request
gh pr checks develop --watch && git push origin develop:main                # fast-forward: the pull request closes as merged
ssh <server>, git pull --ff-only, make all-production                       # or only the web that changed
```

GitHub's merge buttons write new commits on `main` and leave `develop` behind: don't use them here.

## Tests

`make test` runs everything:

- the Go tests next to their code in `ravazque/server/`, `awards/` and `memoriam/`. The analysis is checked against saved golden files, key order
  included;
- the browser app's tests in `ravazque/web/src/` (Vitest), which also check that every text key exists in both languages;
- `tools/update.sh selftest`, the update script's own checks, and `tools/make-test.sh`: every command exists in the three
  webs, production only starts from `main`, and `fclean` deletes nothing that must stay.

Fixtures are anonymised or synthetic.

## Customising

- `ravazque/server/core/data/colors.json`: the site's colours, light and dark. First the ones changed one at a time by a plain
  name (piscine, common-core, outer-core, alumni, frozen, black-hole, ok, outstanding, fail), each saying who or what it
  marks, then the rest; VS Code shows a colour picker beside each value (`colors.schema.json`).
- `ravazque/server/core/data/ui.json`: the neutral colours, type, spacing, breakpoints and panel layout; with `colors.json`,
  served as `/ui.css`.
- `ravazque/web/src/styles/spacing.css`: every distance and line of each page, section by section, to tune by hand (negative
  values bring things closer).
- `ravazque/web/src/styles/zoom.css`: the panel that opens a chart large (width, height, position, padding, the chart's
  height, how dark the page behind gets).
- `ravazque/server/core/data/i18n/{en,es}.json`: every text; both files must have the same keys.
- `ravazque/server/core/data/tracks.json`: which Common Core milestone each project belongs to, for the C and the Python
  tracks. Any other 42cursus project counts as Outer Core.
- `ravazque/server/core/data/skills.json` (skill order) and `rncp.json` (the projects behind each RNCP tag).
- `ravazque/server/core/data/holygraph.json`: the holy graph's structure, built by `tools/holygraph/build.py` (`make holygraph`);
  the owner's editor in dev draws over it.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](CODE_OF_CONDUCT.md).

## Licence

[AGPL-3.0](LICENSE). If you run a modified version as a network service, you must offer its source to its users.

Font: Schibsted Grotesk, SIL Open Font License 1.1 ([docs/licenses/OFL-SchibstedGrotesk.txt](docs/licenses/OFL-SchibstedGrotesk.txt)).
