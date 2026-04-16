# Release

## GitHub Release Artifacts

`wacli` uses GoReleaser (`.goreleaser.yaml` for macOS, `.goreleaser-linux-windows.yaml` for linux/windows) and the GitHub Actions workflow `.github/workflows/release.yml`.

To cut a release:

1. Tag and push:
   - `git tag vX.Y.Z`
   - `git push origin vX.Y.Z`
2. Wait for the GitHub Actions “release” workflow to publish the release artifacts.

To re-release an existing tag, run the workflow manually and pass the tag (e.g. `v0.1.0`).

Expected macOS artifact name (used by the tap updater):

- `wacli-macos-universal.tar.gz`

Other artifacts:

- `wacli-linux-<arch>.tar.gz`
- `wacli-windows-<arch>.zip`

## Homebrew Tap

The release workflow updates `steipete/homebrew-tap/Formula/wacli.rb` automatically after the macOS artifact is published.

Required repository secret:

- `HOMEBREW_TAP_TOKEN`: token with write access to `steipete/homebrew-tap`

To backfill an existing release, rerun the `release` workflow manually with `tag: vX.Y.Z`.
