---
title: Release Process
---

Release Please prepares releases from conventional commits on `main` and creates strict semantic-version tags. The release workflow builds and publishes the release assets on GitHub. Updating the Homebrew tap remains a separate manual step after the GitHub release exists.

## 1. Merge conventional commits

Release Please reads the commits that reach `main`. Squash merges use the pull request title as the commit subject, so title pull requests with a conventional prefix:

- `feat:` opens a minor release, and `feat!:` or a `BREAKING CHANGE:` footer opens a major release;
- `fix:`, `fix(deps):`, and `perf:` open a patch release; and
- `docs:`, `chore:`, `ci:`, `style:`, `refactor:`, `test:`, and `build:` commits do not open a release on their own.

Do not edit `CHANGELOG.md`, the versioned install examples in `README.md`, or `.release-please-manifest.json` by hand for a release. Release Please updates all three files in its release pull request.

## 2. Release Please opens a release pull request

After a qualifying commit reaches `main`, the Release Please workflow opens or updates a release pull request with the proposed version, `CHANGELOG.md`, the versioned install examples in `README.md`, and `.release-please-manifest.json`. Pull request CI must pass before the pull request merges. Merging the release pull request creates the tag and the GitHub release.

Tags must use the exact form `vMAJOR.MINOR.PATCH`. The release workflow rejects prerelease suffixes, build metadata, leading-zero components, and any other tag format. A manually pushed tag in `vMAJOR.MINOR.PATCH` form still triggers the same release workflow.

## 3. GitHub Actions builds and publishes

The tag created by the merged release pull request triggers `.github/workflows/release.yml`. On an Ubuntu runner, the workflow:

1. checks out the repository and installs the Go version declared by `go.mod`;
2. runs the race-enabled test suite and `go vet`;
3. cross-compiles a static `darwin/arm64` binary with `CGO_ENABLED=0`, embedding the tag's version without the leading `v`;
4. packages `qemu-manage`, `LICENSE`, and `README.md` as `qemu-manage_<version>_darwin_arm64.tar.gz`;
5. generates `checksums.txt` containing the archive's SHA-256 checksum; and
6. uploads the archive and `checksums.txt` to the GitHub release that Release Please created, or creates the release with generated release notes for a manually pushed tag.

Wait until both the workflow and the published GitHub release succeed. Do not update downstream packaging to reference an unpublished archive, and do not invent or precompute the release checksum.

## 4. Update the Homebrew tap manually

After the release assets are public, update:

```text
bradsjm/homebrew-tap/Formula/qemu-manage.rb
```

Change the formula's:

- `version` to the semantic version without `v`;
- release `url`, preserving the leading `v` in the GitHub release directory but omitting it from the archive filename; and
- `sha256`, copied verbatim from the published `checksums.txt`.

Validate the tap checkout before committing:

```sh
brew style bradsjm/tap/qemu-manage
brew audit --strict --online bradsjm/tap/qemu-manage
brew reinstall --build-from-source --verbose bradsjm/tap/qemu-manage
brew test bradsjm/tap/qemu-manage
qemu-manage --version
```

Commit and push the formula update only after those checks pass. The release is not complete until the tap is updated.

The tap update is intentionally manual. Do not add cross-repository credentials or modify `bradsjm/homebrew-tap` from the release workflow.
