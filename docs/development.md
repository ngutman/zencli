# Development

## Requirements

- Go `1.25.x`
- Git
- optional: GitHub CLI (`gh`) for release work

## Build

```bash
make build
```

Binary output:

```text
./bin/zen
```

Run locally:

```bash
make zen -- --help
make zen -- tickets search --help
```

## Test

```bash
make test
```

## Format

Install local tools:

```bash
make tools
```

Format the repository:

```bash
make fmt
```

Verify formatting in CI style:

```bash
make fmt-check
```

## Lint

```bash
make lint
```

## Full local CI pass

```bash
make ci
```

## Project layout

```text
cmd/zen/                binary entrypoint
internal/cmd/           CLI command definitions
internal/config/        saved account metadata and config paths
internal/secrets/       keyring-backed secret storage
internal/zendeskapi/    Zendesk API client and response types
internal/outfmt/        JSON / plain output helpers
docs/                   product and developer documentation
```

## Version stamping

`make build` injects:

- `version`
- `commit`

into `internal/cmd` via linker flags.

If there is no git tag / commit available, the binary falls back to `dev`.

## Notes about auth in development

- API tokens are easiest for local testing
- imported OAuth bearer tokens are also supported
- full Zendesk browser OAuth flow is not implemented yet

## Common local commands

```bash
make zen -- auth list
make zen -- --account work tickets search --status open
make zen -- --account work tickets content 12345
make zen -- --account work tickets attachments download 12345 --include-inline-images --only-images
```
