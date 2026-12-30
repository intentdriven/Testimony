---
id: adr-2612292328361702
slug: limit-browser-access-to-the-active
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-29T23:53:53Z
date: 2026-12-29
supersedes: null
superseded_by: null
related_intents: [itd-2612290948225168, itd-2612281446377500]
related_rfcs: []
related_adrs: []
---

# ADR-2612292328361702: Limit browser access to the active Testimony run

## Context

The [local browser interface](0002-local-browser-interface.md) serves
recordings, transcripts, and exports on a loopback port. Other programs
on the computer can reach the port. A listener address identifies the
server but supplies no evidence that the person starting Testimony
intends to give a particular tab access.

## Decision

Each run creates a random key. The terminal displays a private link
containing that key in the URL fragment. The default browser opens with
a separate one-use link that expires after two minutes. The tab removes
the fragment, exchanges the automatic link if necessary, and sends an
authorisation header on same-origin library requests. It keeps access in
tab storage when available.

Video, audio, and downloads use separate signed links. Each link permits
only reads of the named resource and query during the current run. The
archive link includes the revision shown in the export preview.

## Alternatives Considered

- A loopback address alone avoids credentials but lets other local
  processes read private sessions.
- A shared browser cookie simplifies media requests but also unlocks
  unrelated tabs and can reach other ports on the same host.
- A private link keeps automatic opening and lets the operator explicitly
  grant another tab access. Native media and downloads need scoped links.

## Consequences

- Stopping the command invalidates all links. The terminal output and
  individual download URLs are sensitive while the server runs.
- Browsers with tab storage disabled require the full link after a reload.
- The links control access through the server. Local file permissions and
  the security of the browser and the operating system remain essential.
