# Testimony in a terminal

The [selected intent](../intents/shipped/itd-2612281446385526-a-compact-session-summary-shows-alice.md) and [specification](../specs/closed/spc-2612281448085519-a-compact-session-summary-shows-alice.md) cover a compact session summary and an optional guided review. The terminal keeps its scrollback. No step needs another package or a running browser.

## Stop conditions

Stop before automatically selecting a recent session, writing a file on launch, changing an existing redirected stream, adding a dependency or moving a human decision outside the established append path. A failed prompt, unknown answer or loss of input cannot authorise a save.

## Direction

On 28 December 2026 the maintainer selects the summary and guide. A commands-only design is cheaper to maintain but leaves a new reviewer to learn the sequence. A full-screen library helps compare many sessions but duplicates the browser library and requires terminal restoration, navigation and resize handling. A one-screen summary and line prompts work with the existing command parser, session contract and three review queues.

The reference CLI uses a compact title, facts and a single next command. Its summary renderer, role palette and numbered interview are the references for this design. The person's terminal supplies the colours. A small mark or word carries the meaning in monochrome. Testimony retains its own name and vocabulary. The command stays visible in scrollback, complete and ready to copy.

## Start

Bare `testimony` on a terminal uses the current directory only. Outside a session it introduces three entry points and one next action. A redirected bare invocation preserves usage on the error stream and status 2. Full help remains available through `testimony help` and `testimony help COMMAND`.

```text
  testimony

  Try an offline sample
  Open the browser    testimony ui
  Explore commands    testimony help

  Run testimony sample
```

## Session

`testimony status [-session DIR]` reads a named session or infers it from the current directory. Bare invocation inside that folder shows the same human summary. A valid session takes precedence over the start view. A broken session reports an error. The summary never walks parents or selects a different session.

```text
  testimony status
    testimony demo · P1

  Waiting for review
    Findings                2
    Test drafts             0
    Code references         1

  Run testimony review -guided
```

Count pending proposals after applying the last human decisions. Lead to the first non-empty queue in the order shown. If there is no review, offer the next available step for the files present, such as transcription, merge or report. Offer help when the only next input must come from the operator. A busy session or unreadable records must never look like an empty queue.

Use two columns for labels and counts. Aim for at most 52 columns for the summary body and test it at 40. Keep commands, evidence, paths and diagnostics whole. Colour is optional. Respect `NO_COLOR`, `TERM=dumb` and redirection. Use plain ASCII for controls in a non-Unicode locale.

## Guide

`testimony review -guided [-kind findings|tests|refs] [-session DIR]` is explicit. It reuses the normal ordering, evidence, duplicate checks, draft edits, optional reference context and saved confirmations. Keep ordinary review and single-decision invocations available. The guide requires an interactive terminal, and direct decision flags and the guide cannot be combined.

```text
  F-002   Preference   00:38
  "I like this dark mode toggle"

  c  Confirm      Keep for follow-up
  r  Reject       Set aside
  d  Duplicate    Choose the original
  s  Skip         Leave pending
  q  Quit         Finish this review

  Choice   c
  Save F-002 as confirmed?
  y  Save    b  Back    q  Quit
```

A finding offers confirm, reject or duplicate. A draft offers accept, edit or reject. A reference offers accept or reject. The guide also accepts the corresponding displayed numbers. Enter at the choice skips. A question mark explains the action. Duplicate prompts require the original finding. An edit goes through the normal field prompts and previews its result. Save follows the final choice, including a duplicate target or a completed edit. Only an explicit yes appends. Back returns to this item. Quitting, skipping or losing input leaves that item pending.

## Checks

- Run the built executable from an empty directory and a disposable sample, using a real terminal and a pipe. Verify the suggested command with an explicit session path containing spaces.
- Open the sample in both interfaces. Compare counts after accepting, rejecting, skipping and correcting a decision. Preserve the previous file on back or EOF.
- Check each queue, an empty queue, a damaged stream and a session in use. Compare existing scripted outputs and exit codes.
- Keep the full evidence visible in narrow terminals. Check monochrome and ASCII layouts as well as an interactive colour display.
