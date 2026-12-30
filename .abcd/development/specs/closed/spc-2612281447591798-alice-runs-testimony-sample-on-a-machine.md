---
id: spc-2612281447591798
slug: alice-runs-testimony-sample-on-a-machine
intent: itd-2612281443293716
origin: researcher-authored
production_mode: hand-written
---
# Try a complete session offline with one command

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281443293716](../../intents/shipped/itd-2612281443293716-alice-runs-testimony-sample-on-a-machine.md).

## Stop conditions

Stop if the sample needs a checkout or network, writes into an existing session or renders from a stored report.

## Design

### Create a disposable study

Embed the manifest and five input streams at build time. Allocate a fresh directory under the selected root, assign its session identity, then use the ordinary merge and report operations. Preserve synthetic proposals and verdicts for review. Offer the report and accepted tests without installing any helpers.

## Footprint

- packages: examples, internal/sample, internal/cli, cmd/testimony
- tests: Bundle the example inputs, Build the sample with the production pipeline.

## Steps

1. Bundle the example inputs
   - packages: examples, internal/sample
   - tests: Check the embedded input set, synthetic identifiers and independent roots. Exclude generated files, models and media.
   - needs: none
2. Build the sample with the production pipeline
   - packages: internal/sample, internal/cli, cmd/testimony
   - tests: Run with no helpers, compare repeated merge and report bytes, then exercise two concurrent runs and both printed commands.
   - needs: 1
