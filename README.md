# unq

Tiny macOS CLI that removes the quarantine flag (`com.apple.quarantine`) from an app **or a binary**.

`unq` detects `gum` automatically and uses it for the UI (style, picker, confirm, spinner).
Without `gum` (or with `--no-gum`), it falls back to a native Go UI.

## Why

The original Bash script (`unquarantine.sh`) worked well, but `unq` aims to be:

- portable as a **single binary**
- easy to ship through **releases**
- free of runtime dependencies (`gum`, `python3`)

## Usage

```bash
# direct mode
unq /Applications/Foo.app
unq ~/.local/bin/my-binary

# picker by default (when run in a terminal)
unq

# options
unq --interactive
unq --dry-run
unq --verbose
unq --no-gum   # force the native UI
```

## Picker and scanned folders

By default, `unq` scans:

- `/Applications` (apps)
- `~/Applications` (apps)
- `~/.local/bin` (binaries)
- `/opt/homebrew/bin` (binaries)

Items are sorted by **date added** (newest first) and show their **source folder** (`/Applications`, `~/.local/bin`, etc.).

A spinner runs while scanning and while removing the flag.

## YAML config

Created automatically on first run:

`~/.config/unq/config.yaml`

Example:

```yaml
scan_paths:
  - path: /Applications
    kind: app
  - path: ~/Applications
    kind: app
  - path: ~/.local/bin
    kind: bin
  - path: /opt/homebrew/bin
    kind: bin
max_display: 25
```

Add or remove `scan_paths` as you like.

## Incremental cache

`unq` keeps a cache in `~/Library/Caches/unq/cache.json`:

- a folder that has not changed is not scanned again
- only new or changed items are recomputed

Goal: keep the picker **instant** after the first scan.

## Exit codes

- `0` success
- `2` invalid usage
- `3` path not found
- `4` invalid path (neither a `.app` nor an executable binary)
- `5` could not remove the flag
- `6` cancelled by the user

## Install

### Homebrew

```bash
brew tap JeremieAlcaraz/tap https://github.com/JeremieAlcaraz/homebrew-tap
brew install unq
```

## Release

### Preview locally

```bash
goreleaser release --snapshot --clean
```

### Publish on GitHub (automatic)

The `.github/workflows/release.yml` workflow publishes a release for every `v*` tag.

```bash
git tag v0.1.0
git push origin v0.1.0
```

### Publish on Gitea (manual)

```bash
goreleaser release --skip=publish --clean
tea releases create --repo jeremiealcaraz/unq --tag v0.1.0 --title v0.1.0
tea releases attach --repo jeremiealcaraz/unq --tag v0.1.0 dist/*
```

## Development

```bash
go test ./...
```
