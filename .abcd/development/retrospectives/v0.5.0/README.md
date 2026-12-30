---
release: v0.5.0
previous_release: v0.4.0
date: 2026-12-30
intents: [itd-3, itd-8, itd-9, itd-10, itd-11, itd-12, itd-2612281443293716, itd-2612281445248811, itd-2612281445272390, itd-2612281445280803, itd-2612281445280911, itd-2612281445293471, itd-2612281445295177, itd-2612281445307644, itd-2612281446367122, itd-2612281446377500, itd-2612281446379396, itd-2612281446385526, itd-2612290948225168, itd-2612291337481837, itd-2612291347570955, itd-2612291348207288, itd-2612291521091125]
audited: [itd-3, itd-8, itd-9, itd-10, itd-11, itd-12, itd-2612281443293716, itd-2612281445248811, itd-2612281445272390, itd-2612281445280803, itd-2612281445280911, itd-2612281445293471, itd-2612281445295177, itd-2612281445307644, itd-2612281446367122, itd-2612281446377500, itd-2612281446379396, itd-2612281446385526, itd-2612290948225168, itd-2612291337481837, itd-2612291347570955, itd-2612291348207288, itd-2612291521091125]
unaudited: []
audit_receipts: [rcp-d9678d4d4b1c, rcp-234149889a14, rcp-f14572859148, rcp-5ef93c710261, rcp-fcf0bc47445c, rcp-f0dc788dae6b, rcp-b0d6468f9123, rcp-3389c7943f4f, rcp-cbf275fb4e5f, rcp-a2afff7a6834, rcp-649116b906d2, rcp-c83bdca01906, rcp-8e4f507f677a, rcp-2f5274b8f9e1, rcp-a64737361d35, rcp-b90cd0dfa733, rcp-7799ed35be49, rcp-198b99fe98d0, rcp-e640dab88d9a, rcp-f7c4a61b8924, rcp-19f106c901f6, rcp-ad1ffa65f4ce, rcp-ab712f969cce]
---

# Retrospective for v0.5.0

What v0.5.0 shipped is in [its changelog section](../../../../CHANGELOG.md#050---2026-12-30). Each intent's audit notes stay on the intent and are linked here, not repeated.

| Intent | Impact | Audit notes |
|---|---|---|
| [itd-3](../../intents/shipped/itd-3-codebase-mapping.md) Findings Land in the Code, Not Just the Report | additive | [audit notes](../../intents/shipped/itd-3-codebase-mapping.md#audit-notes) |
| [itd-8](../../intents/shipped/itd-8-local-analysis.md) A Findings File That Says Where It Was Analysed | breaking | [audit notes](../../intents/shipped/itd-8-local-analysis.md#audit-notes) |
| [itd-9](../../intents/shipped/itd-9-regression-test-drafting.md) A Confirmed Bug Arrives With Its Test Already Written | additive | [audit notes](../../intents/shipped/itd-9-regression-test-drafting.md#audit-notes) |
| [itd-10](../../intents/shipped/itd-10-fixed-session-location.md) Every Session Lands in the Same Place, However You Ran It | breaking | [audit notes](../../intents/shipped/itd-10-fixed-session-location.md#audit-notes) |
| [itd-11](../../intents/shipped/itd-11-terminal-cast-import.md) A Terminal Recording Arrives the Way a Voice Recording Already Does | additive | [audit notes](../../intents/shipped/itd-11-terminal-cast-import.md#audit-notes) |
| [itd-12](../../intents/shipped/itd-12-session-dir-inference.md) `cd` Into a Session and Every Command Just Knows | additive | [audit notes](../../intents/shipped/itd-12-session-dir-inference.md#audit-notes) |
| [itd-2612281443293716](../../intents/shipped/itd-2612281443293716-alice-runs-testimony-sample-on-a-machine.md) Try a complete session offline with one command | additive | [audit notes](../../intents/shipped/itd-2612281443293716-alice-runs-testimony-sample-on-a-machine.md#audit-notes) |
| [itd-2612281445248811](../../intents/shipped/itd-2612281445248811-installing-testimony-gives-alice-a.md) Install the intended executable and verify the first run | fix | [audit notes](../../intents/shipped/itd-2612281445248811-installing-testimony-gives-alice-a.md#audit-notes) |
| [itd-2612281445272390](../../intents/shipped/itd-2612281445272390-command-help-gives-alice-a-short-way-to.md) Find the right command and recover from a failed run | additive | [audit notes](../../intents/shipped/itd-2612281445272390-command-help-gives-alice-a-short-way-to.md#audit-notes) |
| [itd-2612281445280803](../../intents/shipped/itd-2612281445280803-alice-retries-transcription-or-imports-a.md) Replace a recording or terminal import without losing evidence | fix | [audit notes](../../intents/shipped/itd-2612281445280803-alice-retries-transcription-or-imports-a.md#audit-notes) |
| [itd-2612281445280911](../../intents/shipped/itd-2612281445280911-alice-records-microphone-audio-or-tries.md) Finish a recording with the right clock and complete events | fix | [audit notes](../../intents/shipped/itd-2612281445280911-alice-records-microphone-audio-or-tries.md#audit-notes) |
| [itd-2612281445293471](../../intents/shipped/itd-2612281445293471-speech-clicks-and-terminal-output-follow.md) Keep speech and events aligned from capture to issue drafts | fix | [audit notes](../../intents/shipped/itd-2612281445293471-speech-clicks-and-terminal-output-follow.md#audit-notes) |
| [itd-2612281445295177](../../intents/shipped/itd-2612281445295177-reviewers-can-replace-an-unchecked.md) Keep human decisions intact through retries and corrections | fix | [audit notes](../../intents/shipped/itd-2612281445295177-reviewers-can-replace-an-unchecked.md#audit-notes) |
| [itd-2612281445307644](../../intents/shipped/itd-2612281445307644-alice-can-import-a-long-session-open-its.md) Work through long recordings without repeatedly scanning the session | fix | [audit notes](../../intents/shipped/itd-2612281445307644-alice-can-import-a-long-session-open-its.md#audit-notes) |
| [itd-2612281446367122](../../intents/shipped/itd-2612281446367122-the-testimony-ui-command-opens-a-local.md) Open a local session library from the same executable | additive | [audit notes](../../intents/shipped/itd-2612281446367122-the-testimony-ui-command-opens-a-local.md#audit-notes) |
| [itd-2612281446377500](../../intents/shipped/itd-2612281446377500-alice-records-narration-in-the-browser.md) Record, import and recover audio in the local browser | additive | [audit notes](../../intents/shipped/itd-2612281446377500-alice-records-narration-in-the-browser.md#audit-notes) |
| [itd-2612281446379396](../../intents/shipped/itd-2612281446379396-in-the-browser-alice-selects-a-finding.md) Review a finding alongside its quote and export the report | additive | [audit notes](../../intents/shipped/itd-2612281446379396-in-the-browser-alice-selects-a-finding.md#audit-notes) |
| [itd-2612281446385526](../../intents/shipped/itd-2612281446385526-a-compact-session-summary-shows-alice.md) See the next action and review evidence in the terminal | additive | [audit notes](../../intents/shipped/itd-2612281446385526-a-compact-session-summary-shows-alice.md#audit-notes) |
| [itd-2612290948225168](../../intents/shipped/itd-2612290948225168-alice-opens-testimony-on-this-computer.md) Start and review a local session at a comfortable size | additive | [audit notes](../../intents/shipped/itd-2612290948225168-alice-opens-testimony-on-this-computer.md#audit-notes) |
| [itd-2612291337481837](../../intents/shipped/itd-2612291337481837-alice-sets-up-local-transcription-from-a.md) Guide local speech setup and keep the workspace in view | additive | [audit notes](../../intents/shipped/itd-2612291337481837-alice-sets-up-local-transcription-from-a.md#audit-notes) |
| [itd-2612291347570955](../../intents/shipped/itd-2612291347570955-alice-selects-a-sentence-sees-nearby.md) See what happened while a participant spoke | additive | [audit notes](../../intents/shipped/itd-2612291347570955-alice-selects-a-sentence-sees-nearby.md#audit-notes) |
| [itd-2612291348207288](../../intents/shipped/itd-2612291348207288-alice-can-identify-an-exported-study-by.md) Choose a report or the complete session | additive | [audit notes](../../intents/shipped/itd-2612291348207288-alice-can-identify-an-exported-study-by.md#audit-notes) |
| [itd-2612291521091125](../../intents/shipped/itd-2612291521091125-alice-tries-testimony-offline-hears-the.md) Hear and watch an offline sample | additive | [audit notes](../../intents/shipped/itd-2612291521091125-alice-tries-testimony-offline-hears-the.md#audit-notes) |

## What went well

This is the AI assistant's reading of the records, not the product thinker's own account. The product thinker asked to be told what the records show, read this assessment and agreed to file it.

- All 23 planned goals shipped. An AI reviewer checked each against its promises: 89 criteria are met, 8 are met with concerns and none failed.
- `testimony sample` lets a newcomer try a complete session offline, with no microphone, account or speech engine.
- Checking was thorough. The records hold 434 problems, and 430 were resolved before the release.

## What could improve

The assistant's reading, most important first:

- No real people took part in the checks. The research notes state that the checks exclude real participants, physical microphones, Safari and mobile hardware. For a usability tool this is the largest gap, and the audit results cannot show it.
- The work arrived in a rush. 17 of the 23 goals were written in the last three days, and 113 of the 173 commits were made in the last two.
- The newcomer's view came last. The product thinker noticed an artificial hum in the sample's voice after publication, and the release page showed the long change list until a short summary replaced it.

## Lessons learned

- Run one real session with a real person before the next release, because audits and automated checks cannot show whether people can use Testimony.
- Release smaller and more often, because five months of work in one release is hard to check and hard to explain.
- Listen to the sample and read the release page before publishing, because they are the first things a newcomer meets.
- Repeat every check after the last release file is written, because the documentation check was not repeated and later rejected the new release page file.

## Decisions made

The assistant picked these from the decision records as the ones that matter most:

- The browser library runs only on the person's own computer, through a private link that is new at each launch. Recordings stay private, and a session cannot be shared by sending a link.
- New sessions go into one folder in the home folder. They are easy to find, and older scripts that look elsewhere need `-out sessions`.
- The findings file opens with a record of where the analysis ran, as declared by the person who ran it. Testimony v0.4.0 misreads that line, so people who share sessions need to upgrade together.
- The product thinker accepted the risk of releasing the logo before its legal check. The question returns at the next release.

## Metrics

- Intents shipped: 23 (23 with audit notes, 0 without)
- Audit verdicts: MET 89 · MET_WITH_CONCERNS 8 · NOT_MET 0 · INCONCLUSIVE 0
- Gap audit: honoured 101 · diverged 20 · missing 5
- Released: v0.5.0 on 2026-12-30; the previous release, v0.4.0, on 2026-07-24
