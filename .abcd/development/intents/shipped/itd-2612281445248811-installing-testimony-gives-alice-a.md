---
id: itd-2612281445248811
slug: installing-testimony-gives-alice-a
spec_id: spc-2612281448023186
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: fix
origin: researcher-authored
production_mode: hand-written
related_issues: [iss-2612281452326222, iss-2612281457510940, iss-2612281457514962, iss-2612281457516026, iss-2612281457521866, iss-2612281457524476, iss-2612281457526853, iss-2612281457539822, iss-2612281457539678, iss-2612281457544590, iss-2612281457540090, iss-2612281458007964, iss-2612281458019603, iss-2612281513039606, iss-2612281513036317, iss-2612281513040353, iss-2612281513054201]
---

# Install the intended executable and verify the first run

## Press Release

> Installing Testimony gives Alice a working first command for the directory they chose. Optional recording tools can wait until they need them. “Even with an older copy on my path, I can tell which one I am running,” says Alice.

## Why This Matters

A correct download is of little use if a different binary runs next, a helper fails after installation or a release omits a platform.

## Mechanism

Checking the destination and the staged executable before replacement keeps a working installation usable. Running the printed command from another directory exposes any reliance on the installer process.

## Scope Conditions

- Supported macOS and Linux CPU families use a release archive or the documented source build. A release and the current source tree can expose different commands. <!-- cond: cond-2612281448025657 -->

## Acceptance Criteria

- **Given** an invalid flag, missing mandatory tool or unusable destination, **when** the installer starts, **then** it explains the problem before downloading an archive.
- **Given** a staged executable that fails its check, **when** Alice attempts an upgrade, **then** the prior executable remains usable and the source instructions honour the chosen directory.
- **Given** an older copy on the search path and a custom directory, **when** Alice follows the printed advice in a fresh shell, **then** the chosen executable runs and suggestions match its available commands.
- **Given** the four supported target combinations, **when** the release is rehearsed locally, **then** each archive contains the intended executable and the checksum list covers all four.

## Planning basis

This is a retrospective plan for the local work based on `d48237e`. Its criteria describe observable outcomes. The comparison records the evidence and its limits separately.

## Audit Notes

The fidelity review follows comparison with the working tree.

<!-- abcd-review: INGESTED receipt=rcp-3389c7943f4f -->
Fidelity review — receipt rcp-3389c7943f4f (verifier intent-auditor gpt-6).

Provenance: intent-auditor@gpt-6 · rubric_hash sha256:b81f033fe3ed82e2df7be84d53db417ca891ebc280b11f85a53501dfdc4007c2 · prompt_hash sha256:eff6bd449a85681c0189e6082065184bdb528dd3f712d4cca83da26100c4a354
Input attestations: diff:d48237e to local worktree, binary git diffs per cited path in sorted order including untracked files@sha256:cd9799b8e09e0d3dc9f35472e602c59f568fd57aa177183fdadcf5effcb3824c; snapshot:Local working files cited in this review, each once in sorted path order@sha256:04d7687659ddaeb3e87b686497e5c8b8b8a9c85e94b117a8f00a21183f5541c5;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: The installer rejects bad flags, checks the closest existing parent and requires the release tools before the first fetch. Offline checks detect a premature download.
  evidence: install.sh:169 — "if [ ! -w "$parent" ] || [ ! -x "$parent" ]"
  evidence: install.sh:178 — "have shasum || have sha256sum || release_error"
- ac-2 — MET: A failed launch or mismatched version stops replacement. The source command keeps the requested directory, including apostrophes and final newlines.
  evidence: install.sh:282 — "[ "$installed_version" = "testimony $VERSION" ] || release_error"
  evidence: .github/tests/installer.sh:212 — "check_source_tip "$work/Alice's tools" sh "version mismatch""
- ac-3 — MET: A fresh shell finds the chosen executable ahead of an older copy. The installed help determines whether to suggest the sample and browser commands.
  evidence: .github/tests/installer.sh:164 — "another testimony earlier on PATH"
  evidence: install.sh:609 — "command_list=$("$INSTALL_DIR/testimony" help"
- ac-4 — MET: The release loop packages a stamped executable per target. The local rehearsal verifies all four checksums and runs the macOS arm64 executable.
  evidence: .github/workflows/release.yml:196 — "tar -czf "dist/testimony_${TAG}_${goos}_${goarch}.tar.gz" -C dist testimony LICENSE"
  evidence: .abcd/development/research/2026-12-27-first-run-review.md:114 — "archives pass checksum verification. Native execution covers macOS arm64."

Gap audit:
- honoured:
  - Both launch and version checks precede replacement.
    evidence: install.sh:280 — "installed_version="$("$staged" version)" || release_error"
    evidence: install.sh:283 — "mv -f "$staged" "$INSTALL_DIR/testimony""
  - Offline tests detect a fetch before checking the destination or finding a checksum tool.
    evidence: .github/tests/installer.sh:99 — "fetched before checking destination permissions"
    evidence: .github/tests/installer.sh:267 — "downloaded before detecting missing checksum utility"
  - Failure to prepare an optional tool leaves the CLI installed.
    evidence: .github/tests/installer.sh:389 — "missing binary on optional failure"
  - Directory names with final newlines survive copying the printed PATH and help commands into a fresh shell.
    evidence: .github/tests/installer.sh:231 — "trailing newline in PATH"
    evidence: .github/tests/installer.sh:234 — "trailing newline in executable"
  - The offline checks execute the printed source advice after download and verification refusals.
    evidence: .github/tests/installer.sh:216 — "check_source_tip "$work/Alice's tools" sh "archive download failure""
    evidence: .github/tests/installer.sh:239 — "check_source_tip "$expected_dir" "$shell" "$shell $form verification failure""
  - The optional Linux media tool uses the release architecture for each supported CPU family.
    evidence: install.sh:435 — "ja=${plat#linux_}"
    evidence: .github/tests/installer.sh:316 — "for mapping in x86_64:amd64 aarch64:arm64"
- diverged: (none)
- missing: (none)

Scope-condition dispositions:
- cond-2612281448025657 — survived: The four macOS and Linux targets match the local archive checks. The installer tests also cover releases with fewer commands.
  evidence: .github/workflows/release.yml:190 — "darwin/arm64 darwin/amd64 linux/arm64 linux/amd64"
  evidence: .github/tests/installer.sh:182 — "suggested sample for an older release"
<!-- abcd-review-end receipt=rcp-3389c7943f4f -->

## Grounds

- pursued: One correctly quoted command should launch the chosen executable from another directory. Running an older copy or losing the old executable on a failed upgrade would disprove this.
