# Releasing

This repo includes a GitHub Actions release workflow and a GoReleaser config.

## Release flow

1. update `CHANGELOG.md`
2. commit changes
3. create a semver tag
4. push the tag
5. GitHub Actions builds release archives and checksums
6. macOS release binaries are signed and notarized when the Apple secrets are configured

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

## macOS signing and notarization

This repo is configured to sign and notarize the `darwin` CLI binaries during the normal GitHub Releases flow.

The GoReleaser notarization block is enabled only when all required Apple secrets are present in GitHub Actions.

### Apple prerequisites

You need:

- an Apple Developer account
- a `Developer ID Application` certificate exported as `.p12`
- the password for that `.p12`
- an App Store Connect API key exported as `.p8`
- the App Store Connect key ID
- the App Store Connect issuer ID

### GitHub Actions secrets

Add these repository or organization secrets before cutting a release:

- `MACOS_SIGN_P12` — base64-encoded `.p12` certificate contents
- `MACOS_SIGN_PASSWORD` — password for the `.p12` (may be empty if you exported the `.p12` without one)
- `MACOS_NOTARY_KEY` — base64-encoded `.p8` App Store Connect key contents
- `MACOS_NOTARY_KEY_ID` — App Store Connect key ID
- `MACOS_NOTARY_ISSUER_ID` — App Store Connect issuer UUID

Example base64 commands:

```bash
base64 < Certificates.p12 | tr -d '\n'
base64 < ApiKey_ABC123XYZ.p8 | tr -d '\n'
```

### Release result

When those secrets are present:

- Linux and Windows artifacts are built as before
- macOS `amd64` and `arm64` binaries are signed before packaging
- the macOS binaries are submitted to Apple for notarization
- the notarized binaries are the ones included in the release archives

If the secrets are not present, the release still works, but macOS artifacts will be unsigned and unnotarized.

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

If the Apple environment variables are exported locally, the same config can sign and notarize macOS snapshot binaries as well.

## Notes

- release archives are named `zencli_<version>_<os>_<arch>`
- Windows artifacts are zipped
- other platforms are archived as `.tar.gz`
- notarization is configured for standalone CLI binaries, not app bundles or `.pkg` installers

## Verifying a downloaded macOS binary

After downloading and extracting a macOS release archive:

```bash
codesign --verify --verbose ./zen
spctl --assess --type execute --verbose ./zen
xattr -p com.apple.quarantine ./zen 2>/dev/null || true
```
