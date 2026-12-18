# Contributing

Ideas and bugs go in an [issue](https://github.com/ravazque/ravazque.info/issues/new/choose); talk a bigger change through
there before writing it. Security problems go in private: [SECURITY.md](SECURITY.md).

## Set up

You need Docker with the Compose plugin, `make`, and `mkcert` or `openssl`; Go 1.27, Node 26 and Python 3.12 for the tests.

1. `make dev` creates `ravazque/.env` and stops. Fill `SESSION_SECRET` (`openssl rand -hex 32`), `CONTROLLER_NAME` and
   `CONTACT_EMAIL`. Without a 42 application, put any text in `FT_UID` and `FT_SECRET`: only the real sign-in needs them.
2. `make certs`, then `make dev-build`: https://localhost offers eleven synthetic **Test** profiles that sign in without 42.
3. `make awards-dev` is the awards, with student, admin and staff profiles: it creates `awards/.env` the same way, and any text
   does for its 42 application too.

The [README](README.md) has every command, setting and the layout of the repository.

## Send a change

- Branch from `develop` and open the pull request against `develop`, never `main`.
- Write the failing test first, and leave `make test` green: CI runs the same.
- Every text exists in English and Spanish under the same key (`i18n/{en,es}.json`). Code, comments and docs are in American
  English.
- Colors and sizes come from `colors.json` and `ui.json`, never hard-coded. Check a change to a page at 390 and 1440 px, light
  and dark.
- No new dependencies without a reason in the pull request.

## Other people's data

Never commit, paste or attach real 42 data about anyone: no logins, names, emails, photos, seats or API answers. Fixtures are
synthetic or anonymized, and screenshots show only Test profiles. The 42 API's budget is shared by every user: say how many
requests a change adds.

## License

Contributions are under the project's [AGPL-3.0](LICENSE).
