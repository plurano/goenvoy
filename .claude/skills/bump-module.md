---
name: bump-module
description: Bump one goenvoy module's semver and open a release PR.
---

# Skill — `/bump-module`

Bump a single module's version and open the PR that will ship it.

## When to use

The user says "bump <module> <level>" — e.g. "bump arr/sonarr minor". release-please computes versions from Conventional Commits; this skill only forces a version, through an entry in `tools/release-as.txt` that `tools/gen-release-please.sh` writes into `release-please-config.json`.

## Expected arguments

- `$1` — module path relative to repo root, e.g. `arr/sonarr`, `metadata/video/tmdb`.
- `$2` — bump level: `major | minor | patch`.

## Steps

1. Run `git fetch --tags`, then find the latest tag for this module: `bash tools/module-tag.sh latest <module>` (prints nothing when the module has no tag).
2. Compute the next version from `$2`:
   - `major` — `vN.0.0` (next major; reset minor+patch; only if an ADR justifies it and there's a `BREAKING CHANGE:` footer in the pending commits).
   - `minor` — `vN.M+1.0` (new feature, backwards compatible).
   - `patch` — `vN.M.P+1` (fix or dependency-free chore).
3. Run the pre-release audit: `tools/release-check.sh <module> <new-version>`. If it fails (breaking API change without a major bump, tests failing, lint failing) stop and report.
4. Create a branch `release/<module>-<new-version-without-leading-v>`. Add the line `<module> <new-version-without-leading-v>` to `tools/release-as.txt` (create the file if it is missing) and run `bash tools/gen-release-please.sh`; never edit `release-please-config.json` by hand, CI compares it with the generator. Commit with message `chore(<module>): release <new-version>`, push.
5. Open a PR with `gh pr create`:
   - Title: `chore(<module>): release <new-version>`.
   - Body: the forced version and why, plus a checkbox list: `- [ ] apidiff clean (see CI)`, `- [ ] Remove the tools/release-as.txt entry after the release ships`.
6. Report the PR URL to the user. After it merges, the release pull request carries the version; merging that one creates the tag. Then remove the line from `tools/release-as.txt` and run `git fetch --tags && bash tools/gen-release-please.sh` again, or the next release repeats the version.

## Don't

- Don't bump major without a `BREAKING CHANGE:` footer in at least one commit since the prior tag. The CI apidiff gate will fail anyway.
- Don't edit any `CHANGELOG.md`; release-please writes it.
- Don't tag from this skill — merging the release pull request tags.
