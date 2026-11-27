# Repository Guidelines

## Project Structure & Module Organization

Gonic is a Go music server implementing Subsonic/OpenSubsonic APIs. `cmd/gonic/` contains the executable and startup configuration. `server/ctrlsubsonic/` implements client APIs; `server/ctrladmin/` implements the administration interface. Its embedded templates, translations, and static assets live in `server/ctrladmin/adminui/`.

Core packages include `db/` (models and migrations), `scanner/`, `tags/`, `transcode/`, `playlist/`, and `podcast/`. Tests generally sit beside implementation files; API golden responses live in `server/ctrlsubsonic/testdata/`. Deployment examples are in `contrib/`, and CI workflows are in `.github/workflows/`.

## Build, Test, and Development Commands

Use the Go version declared in `go.mod` (currently Go 1.27).

- `go build -o gonic ./cmd/gonic`: build the server.
- `go run ./cmd/gonic -music-path /path/to/music`: run locally with a music directory.
- `go test ./...`: run the complete test suite, matching CI.
- `go test ./server/ctrlsubsonic -run '^TestGetPlaylist$'`: run a focused test.
- `golangci-lint run`: run checks from `.golangci.yml`; CI currently uses v2.14.0.
- `go generate ./server/ctrladmin/adminui`: rebuild minified Tailwind CSS using Node/npm and the pinned generator.

The default build uses Wasm-backed SQLite and tag reading. Audio transcoding requires `ffmpeg`.

## Coding Style & Naming Conventions

Format Go code with `gofmt` and organize imports with `goimports`, as configured in the linter. Use tabs for Go indentation, lowercase package names, exported `CamelCase` identifiers, and descriptive unexported `mixedCase` names. Follow neighboring handler and template patterns. Keep changes scoped; preserve unrelated working-tree changes. Add Simplified Chinese translations to `adminui/locales/zh-CN.json` when introducing admin UI strings.

## Testing Guidelines

Use Go's `testing` package and existing `testify/require` assertions. Name files `*_test.go` and tests `TestBehavior`; use `t.Parallel()` where state is isolated. Add regression tests for behavior changes. CI sets no numeric coverage threshold.

For intentional API response changes, regenerate only the relevant golden fixtures:

```sh
GONIC_REGEN=TestGetPlaylist go test ./server/ctrlsubsonic -run '^TestGetPlaylist$'
```

Review fixture diffs, then rerun tests without `GONIC_REGEN`.

## Commit & Pull Request Guidelines

History mixes brief imperative subjects with scoped messages such as `fix(playlist): ...` and `feat(scanner): ...`; prefer the scoped form. Keep commits focused. PRs should describe behavior changes, link relevant issues, report validation commands, and include screenshots for visible UI changes.

## Configuration & Security

Music requires a configured directory. Podcast and playlist directories are optional; omitting them disables those features. Cache defaults to `./gonic-cache`, and the database to `./gonic.db`. Change the default `admin`/`admin` credentials before exposing the server. Never commit credentials, local databases, caches, or compiled binaries.
