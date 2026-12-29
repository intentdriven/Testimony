---
status: accepted
date: 2026-12-28
decision-makers: the maintainer
---

# Serve the session library from the Testimony command

## Context and Problem Statement

A reviewer needs to record a participant, hear the evidence behind a finding
and export a report without switching between files in a terminal. A session
must stay usable with the existing commands. Audio must stay on the machine.

## Decision Drivers

- Keep installation to one executable for the sample and review workflows.
- Share the on-disk formats, clock, validation and review history.
- Keep speech recognition optional and support offline use after setup.

## Considered Options

- A native Apple client offers platform integration and mobile capture but
  requires a separate build, distribution and speech runtime.
- A standalone browser app supports mobile installation but needs its own
  session store, model delivery and file interchange.
- An interface served by the command can reuse the installed engine and
  the existing session library on the same computer.

## Decision Outcome

The `ui` command serves embedded assets on an ephemeral loopback port.
The browser captures and decodes audio. Go writes the session files and
runs the same pipeline as the command line. The interface uses only a
local whisper.cpp installation for speech. Analysis remains a separate
text request and validated answer.

### Consequences

- Sample, review and report export work with no model or internet access.
- The server and browser run on the same trusted machine. A phone cannot
  open a library served by a different device.
- Microphone access and supported import formats depend on the browser.
  The tab holds unsaved audio in memory and must stay open during capture.
- Serve only the chosen library while the operator keeps the command open.
  There is no account or user separation within that local server.
