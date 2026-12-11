# Disqus

Comments from [Disqus](https://disqus.com) for [Kosatka](https://github.com/kosatka-cms/kosatka):
the content types you choose show a Disqus thread in place of the
site's own comments.

## Install

A site with modules from outside the engine builds its own binary
(`kosatka.Main`); `app module add` adds this one to it:

```bash
app module add github.com/kosatka-cms/kosatka-module-disqus
go build -o app .
```

Then enable *Disqus* on the site's Modules page: it installs its
settings table. See [Using modules](https://kosatka-cms.github.io/kosatka/modules/using-modules/).

The module needs Kosatka 0.1.2 or later.

## Set up

**Configuration → Disqus** (`/admin/config/disqus`):

| Setting | |
|---|---|
| Shortname | The site's shortname in Disqus: `example` for example.disqus.com (Disqus admin, *Settings → General*). Empty - the site's own comments everywhere |
| Content types | Their items show the Disqus thread in place of the site's comments |
| Load | *When the visitor nears the comments* (the default), or *on a click of "Show the comments"*: Disqus's scripts and trackers then load only for a visitor who asks |
| An item's thread | *By the item's id* (the default): the thread's identifier is `node/<id>`, so a new address keeps the thread. *By the item's address*: no identifier, Disqus finds the thread by the page's address - for threads a site moved from another engine made without identifiers |

The thread's address is the site's (`public_base_url`) with the item's
path, its title the item's, its language the page's.

An item whose comments are *hidden* shows no thread either. The site's
own comments of these types stay in the database, out of sight; the
*Comments* counts of Views count only them.

The status report warns while the shortname is empty.

## How it looks

The thread goes where the site's comments would be, under the
*Comments* heading, in the same `#comments` section, so links to
`#comments` lead to it and the theme styles it as comments. Disqus takes
the page's colours when it loads; when a visitor switches the theme's
colour scheme (`data-bs-theme`), the thread loads again in the new one.

## Permission

*Administer Disqus*, for the settings page.

## Translations

The module's own strings: English, Russian, German and Spanish
(`translations/`).

## Development

The tests: `go test ./...`; on MySQL and PostgreSQL `go test -tags
dbintegration ./...` with `KOSATKA_TEST_MYSQL_DSN` and
`KOSATKA_TEST_POSTGRES_DSN` set (the engine's `docker-compose.test.yml`).
A change of `ent/schema`: `go generate ./ent`, then `go run
./cmd/migrations -name <name>` with the same databases.

## Releases

Each `vX.Y.Z` tag on main publishes a
[GitHub release](../../releases) with notes from the merged pull
requests (`.github/workflows/release.yml`). A site with the module sees
a newer release on its status report; a release fixing a security issue
has a `## Security` section in its notes, and sites mark it as a
security update.

## License

MIT
