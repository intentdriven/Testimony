# Release gate — the pre-tag procedure

The release PR rolls the accumulated `## [Unreleased]` section into a dated
`## [X.Y.Z] - <date>` heading and sets `VERSION="vX.Y.Z"` in `install.sh`.
On merge to `main`, `auto-release.yml` checks that the installer pin matches
the new version before creating the tag. It calls `release.yml` with that
same commit. A push with no new release leaves the existing tag alone.

The whole path runs on the built-in `GITHUB_TOKEN` — no personal access token,
no standing secret. Tags are immutable; a publish is idempotent and self-healing
(a missing Release is re-cut from the tagged commit, never a moved-on HEAD).

## Before the first real release: run the rehearsal

`release.yml` carries a `workflow_dispatch` **rehearsal**. Trigger it once before
the first public release. It arms the full gate against a simulated changelog
roll and reviewed-content commit, asserts the gate admits it, and **publishes
nothing** — no tag, no Release, no attestation. A green rehearsal is the
precondition for trusting the gate with a real tag: it proves the gate can be
satisfied before the repo goes public, closing the private→public activation gap
that otherwise surfaces only at the first real release.

## Deterministic gates (CI-enforced)

The `release.yml` `verify` job runs these, in order, on the released commit.
`release.yml` is authoritative; this list is the human-readable mirror.

1. Check the installer version against the release tag (except during rehearsal).
2. Check installer syntax and run its offline tests.
3. Format (gofmt), build, vet, test and test with the race detector.

The publish job builds four versioned archives and checksums, then tests
installation from the native archive. For a public release it also attests
the assets. It checks the published downloads against the manifest and
verifies the public installation path.

## Semantic gates (host-run, before the tag)

No semantic detector is configured for this repo, so the deterministic gates
alone admit a release and the receipt gate requires nothing — no host-run pass is
silently treated as missing. Opt in later by adding detectors to the release
gate; until then the release publishes on the deterministic gates.

## Reviews charter — sha-keyed receipt directories

Should this repo adopt a dated-review-dir discipline, the sha-keyed receipt
directories under `.abcd/work/reviews/<commit-sha>/` are **exempt** from the
dated-directory shape: they are keyed by commit, not date, so the two review
conventions do not collide.

## Procedure

1. Open a PR with the changelog heading and matching installer version. Merge it after the required checks pass.
2. `auto-release.yml` tags `vX.Y.Z` on the merged commit and publishes, gated on
   `verify` and the packaging checks.
