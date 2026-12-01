# site

The product page at [plsremind.com](https://plsremind.com): one page that says what plsremind is and leads to the
dashboard and to the support Discord. It belongs to the official instance; a self-hosted plsremind does not need it.

A small Go server renders the page once at start, with the links from its settings, and serves it with its fonts and
images. The page has no script and loads nothing from another host; the fonts are Inter and JetBrains Mono under the
SIL Open Font License (`web/static/fonts/OFL-*.txt`).

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `PLSREMIND_SITE_DASHBOARD_URL` | `https://app.plsremind.com` | Where "Open dashboard" leads. |
| `PLSREMIND_SITE_DISCORD_URL` | empty | The support server's invite. Without one, the page shows no Discord link. |
| `PLSREMIND_SITE_LISTEN_ADDR` | `:8080` | Where the server listens. |

`/healthz` answers `ok`; the image's health check runs `plsremind-site health`, which asks it.

## Working on it

```sh
cd site
go test ./...
PLSREMIND_SITE_DISCORD_URL=https://discord.gg/example go run .
```

Then open http://localhost:8080. The page is `web/index.html.tmpl`, its styles `web/static/styles.css`; files under
`web/static/` are served with a fingerprint of their content, so they can be cached for good.

## The image

`ghcr.io/rayakame/plsremind-site` is built by `.github/workflows/site.yml` on every push to `main` that changes
`site/`, for amd64 and arm64, and tagged `main` and with the commit's SHA. It is not part of plsremind's releases.
