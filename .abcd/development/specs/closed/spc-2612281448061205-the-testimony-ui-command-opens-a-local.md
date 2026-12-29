---
id: spc-2612281448061205
slug: the-testimony-ui-command-opens-a-local
intent: itd-2612281446367122
origin: researcher-authored
production_mode: hand-written
---
# Open a local session library from the same executable

## Summary

Retrospective plan for the local changes based on `d48237e`. The acceptance criteria belong to [itd-2612281446367122](../../intents/shipped/itd-2612281446367122-the-testimony-ui-command-opens-a-local.md).

## Stop conditions

Stop if opening the library starts a recording or requires a separate service, a model or network access beyond the local computer.

## Design

### Bring the session directory into a browser

Serve embedded application files from an ephemeral loopback listener for the command lifetime. Enumerate visible direct child directories using their manifests. Show a recoverable empty or unreadable state, open existing CLI captures and call the shared sample and merge operations on request. Follow ADR 0002.

## Footprint

- packages: cmd/testimony, internal/cli, internal/webui, internal/sample, internal/timeline
- tests: Serve the application and list existing sessions, Open a sample or an existing capture.

## Steps

1. Serve the application and list existing sessions
   - packages: cmd/testimony, internal/cli, internal/webui
   - tests: Exercise opener and manual launch, explicit roots, missing manifests, library retry, search and shutdown.
   - needs: none
2. Open a sample or an existing capture
   - packages: internal/webui, internal/sample, internal/timeline
   - tests: Create a sample without helpers and build a missing timeline through the existing merge path.
   - needs: 1
