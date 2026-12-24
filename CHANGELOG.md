# Changelog

## v0.1.4 - 2026-12-24

### Fixed

- Redact private ticket comments in JSON output by default (#1).
- Use the correct Go module path, `github.com/ngutman/zencli` (#1).
- Enable CGO in macOS release builds so saved credentials work with Keychain (#1).

## Earlier releases

### Added

- initial `zencli` MVP
- saved account profiles with keyring-backed secret storage
- API token auth and imported OAuth bearer-token auth
- ticket search, metadata fetch, tag fetch, content fetch, comments, audits
- safe ticket updates for team/group reassignment and private internal notes
- explicit client-side guardrail that rejects public ticket comments without approval
- attachment listing and downloading
- groups and users helper commands
- JSON and plain TSV output modes
- Makefile, CI workflow, and GoReleaser config
- GitHub Release flow for signed and notarized macOS CLI binaries
- usage, auth, development, and release documentation
- MIT license
