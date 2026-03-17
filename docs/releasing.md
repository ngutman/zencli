# Releasing

This repo includes a GitHub Actions release workflow and a GoReleaser config.

## Release flow

1. update `CHANGELOG.md`
2. commit changes
3. create a semver tag
4. push the tag
5. GitHub Actions builds release archives and checksums

## Example

```bash
git tag v0.1.0
git push origin v0.1.0
```

That triggers:

- `.github/workflows/release.yml`
- `.goreleaser.yaml`

## Supported release targets

Configured in GoReleaser:

- linux amd64 / arm64
- darwin amd64 / arm64
- windows amd64 / arm64

## Manual re-release

The workflow also supports `workflow_dispatch` with a tag input, for example:

```text
v0.1.0
```

## Local snapshot builds

If you want local GoReleaser snapshots, install GoReleaser and run:

```bash
goreleaser release --snapshot --clean
```

## Notes

- release archives are named `zencli_<version>_<os>_<arch>`
- Windows artifacts are zipped
- other platforms are archived as `.tar.gz`
