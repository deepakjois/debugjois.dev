# debugjois.dev static site generator and content

- Run Go and site commands from `site/`, the only module in the root `go.work`. Source paths below are relative to `site/` unless stated otherwise.
- If the repository root contains `.jj/`, use Jujutsu (`jj`) for commits, branches and history, even if `.git/` also exists. Otherwise use Git.
- Use the latest available Go version that satisfies the root `go.work` and the module’s `go.mod`. Follow Go standard library conventions and prefer the standard library over new dependencies.

## Build and verify locally

- Compile with `go build -o debugjois-site .` before the first build and after Go changes. Run `./debugjois-site build` to generate `build/` from the checkout. No sync or cloud credentials are required.
- Use `./debugjois-site build --rebuild` for older notes or changes that affect all monthly archives. A normal build regenerates only the two newest archive months, even on a fresh checkout.
- `./debugjois-site build --dev` additionally renders the untracked `content/scratch.md` at `/scratch`. It fails if the file is absent. Builds do not clean `build/`, so a later normal build can leave scratch output behind.
- For a browser preview, serve `build/` as the web root and serve extensionless files such as `daily` as `text/html`. Check affected pages at desktop and mobile widths.
- After any change under `site/`, run `golangci-lint run`. The root `.golangci.yml` covers gofumpt, staticcheck, govet and ineffassign. Skip separate `go fmt` and `go vet` checks unless there is a specific reason.
- Run `go test ./...` for Go changes. For command flags, use `./debugjois-site <command> --help`.

## Where to make changes

- Edit `content/index.html` for the homepage. Standalone Markdown pages in `content/` require an explicit `generateMarkdownPage` call in `build.go`. They use `templates/page.html` inside the shared `templates/shell.html`.
- Edit `static/styles.css` for styles. The build copies `static/` to the site root, so `static/projects/example.webp` is served at `/projects/example.webp`. Keep generated files out of commits.
- Daily notes come from Obsidian via Google Drive. Keep the `content/daily-notes/YYYY-MM-DD.md` filename and matching `### YYYY-MM-DD` heading so archive links resolve. `![[file.png]]` refers to `content/daily-notes/attachments/file.png`, served at `/images/file.png`.
- `/daily` shows the latest 31 notes. The Atom feed `/daily.xml` uses the same selection but skips today. Use `timezone.go` for site dates.
- For changes to note syntax, check both `newMarkdown` in `build.go` and `transformMarkdown` in `build_newsletter.go`. The site renders HTML with Goldmark while the newsletter transforms the source for Buttondown separately.

## Adding a project to the Fun Tools and Things showcase

- When asked to add a URL, read the linked site, README, repository or gist to verify the name and what the project does. Link to the supplied URL unless the user specifies another destination.
- Check `content/fun-tools-and-things.md` for an existing entry. Add new projects at the top of the requested month, defaulting to the current month. Keep month headings such as `#### Dec 2026` newest first.
- Write one or two short, factual sentences in a neutral voice. Describe what the project does or what makes it interesting. Avoid first-person narration and sales pitches.
- For a gist, add a standalone `Gist: [Name](URL) …` paragraph after that month’s project list. Skip the preview.
- For other projects, use a real screenshot, sample output or demo frame from the project. Otherwise capture the app in use with sample data. If neither is possible, ask for a preview. Crop to the interesting part and save an optimized 16:9 still (typically 800×450) at `static/projects/<slug>.webp`.
- Keep the image and name in one link. The gallery CSS relies on the blank line and two-space indent that put the caption in its own paragraph inside the same list item:

  ```markdown
  - [![What the preview shows](/projects/<slug>.webp) Project Name](URL)

    Short description of the project.
  ```

- Static entries need no CSS changes. If motion helps explain the project, add a short `<slug>-motion.webp` alongside the still. In the showcase section of `static/styles.css`, add `img[src="/projects/<slug>.webp"] { --motion: url("/projects/<slug>-motion.webp"); }`. Keep the still in Markdown. The shared rules handle hover, keyboard focus, touch autoplay and reduced motion.
- Rebuild and check `/fun-tools-and-things`. Verify the link destination, image crop and caption placement, including any previously unpaired entry in the same month.

## Sync and publishing

- `./debugjois-site sync-notes-obsidian` mirrors Drive into `content/daily-notes/`. It overwrites changed files and removes local files and directories absent from Drive. Check for local work before syncing. Changes made only in the checkout won’t survive the next sync.
- `./debugjois-site optimize-attachments --dryrun` previews PNG savings with `pngquant`. Without `--dryrun` it updates files in Drive. See [site/README.md](site/README.md) for credentials and setup.
- `./debugjois-site commit-notes` stages daily notes and commits the entire Git index. Check for unrelated staged files first. `--skip-ci` adds `[skip ci]`. The [scheduled sync workflow](.github/workflows/site-sync-build-deploy.yml) runs `sync-upload.sh`, which can modify Drive attachments, push commits and deploy.
- `./debugjois-site build-newsletter` prints the last complete Sunday–Saturday digest locally. `--post` creates a Buttondown draft. `--post --notify` also sends a notification via Resend. If notification fails, check for an existing draft before retrying.
- Pushes to `main` that change `site/` normally trigger production deployment via [Site Test and Deploy](.github/workflows/site-test-and-deploy.yml). For a manual preview, `./debugjois-site upload --dryrun` reads S3 and lists changes. Without `--dryrun`, it uploads changed files from `build/`, including any leftover scratch output. Use `--source-dir` and `--bucket` to override the defaults.
- For renamed pages, add the old path to `moved` in `cloudfront/domain-redirect-debugjois-dev.js`. The site workflow does not publish the CloudFront Function. Follow [its separate deployment instructions](site/cloudfront/README.md) from the repository root.
