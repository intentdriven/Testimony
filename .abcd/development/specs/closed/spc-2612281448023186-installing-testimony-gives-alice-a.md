---
id: spc-2612281448023186
slug: installing-testimony-gives-alice-a
intent: itd-2612281445248811
origin: researcher-authored
production_mode: hand-written
---
# Install the intended executable and verify the first run

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281445248811](../../intents/shipped/itd-2612281445248811-installing-testimony-gives-alice-a.md).

## Stop conditions

Stop before publication, a signature assertion without evidence or any write to a real installation.

## Design

### Install once and explain the result

Validate flags and parent directories before any fetch. Select the matching target archive and require the existing verification checks to pass. Execute the staged binary to check the version before moving it into place. Handle optional media helpers independently. The source-build route and the release pin must identify their actual capabilities.

## Footprint

- packages: install.sh, .github/tests, README.md, go.mod, .github/workflows
- tests: Check prerequisites and installation paths, Preserve the working executable and print a runnable next step, Rehearse the release artefacts.

## Steps

1. Check prerequisites and installation paths
   - packages: install.sh, .github/tests
   - tests: Exercise missing values, detached input, an explicit destination without HOME and incompatible packages with offline fixtures.
   - needs: none
2. Preserve the working executable and print a runnable next step
   - packages: install.sh, README.md
   - tests: Run the launcher and advice after changing directory, including a path with spaces and an older executable on PATH.
   - needs: 1
3. Rehearse the release artefacts
   - packages: go.mod, .github/workflows, .github/tests
   - tests: Build the four stamped archives, check all digests and execute the native one in a temporary destination.
   - needs: 2
