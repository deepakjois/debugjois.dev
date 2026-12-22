# Site

Static site generator for the main `debugjois.dev` website and daily log.

## Requirements

- Go 1.26+
- optional: `viddy` for `watch.sh`
- AWS credentials for `upload`
- Google Application Default Credentials for `sync-notes-obsidian`

## Setup

Run from `site/`:

```bash
go build -o debugjois-site .
./debugjois-site --help
```

## Common commands

```bash
./debugjois-site build
./debugjois-site build --dev
./debugjois-site build --rebuild
./debugjois-site sync-notes-obsidian
./debugjois-site commit-notes
./debugjois-site commit-notes --skip-ci
./debugjois-site upload
./debugjois-site build-newsletter
./debugjois-site build-newsletter --post
./debugjois-site build-newsletter --post --notify
go test ./...
```

## Content layout

- `content/daily-notes/` - daily Markdown notes named `YYYY-MM-DD.md`
- `content/daily-notes/attachments/` - images and other note assets
- `content/index.html` - homepage content
- `templates/` - page templates
- `static/` - static assets copied into the build output

## Notes

- newsletter posting requires `BUTTONDOWN_API_KEY`
- notification emails require `RESEND_API_KEY`
- `sync-notes-obsidian` pulls daily notes from a Google Drive shared drive (default: `obsidian` / `PersonalKnowledgeWiki` / `daily/`) using Application Default Credentials
- `optimize-attachments` needs `pngquant` and the same credentials, with edit access to the shared drive

## Google Drive access in Amp orbs

Orbs reach Drive without a stored key. The Amp project sets these environment
variables:

```bash
GOOGLE_APPLICATION_CREDENTIALS=/home/user/workspace/repo/site/gcp-credentials-orb.json
GOOGLE_EXTERNAL_ACCOUNT_ALLOW_EXECUTABLES=1
```

`gcp-credentials-orb.json` holds no secret. Google's auth library runs
`scripts/amp-gcp-token.sh`, which mints a project-scoped token with
`amp orb id-token`. Google exchanges it through the `amp-orbs-pool` workload
identity pool and its `amp-orb-provider` provider in the
`daily-notes-obsidian-gdrive` GCP project, then impersonates
`gdrive-obsidian@daily-notes-obsidian-gdrive.iam.gserviceaccount.com`. The
provider only accepts tokens for the listed Amp user and project IDs, and the
service account only trusts each project's subject, so a new Amp project needs
both updated. The `apps.debugjois.dev` repository shares the same pool.
