# How alignment works

In the sample session, Alice starts speaking at 22 seconds and clicks
**Save** again at 24 seconds. The report places the click under her
sentence. To make that match, Testimony first puts speech and actions
on the same clock, then compares their times.

## One session clock

A session has a start time in `manifest.json`. The field `t0_epoch_ms`
counts milliseconds since the Unix epoch. It gives the session a fixed
zero point even when recordings start at different moments.

A browser click carries its own timestamp in milliseconds from `Date.now()`.
The merge step turns it into seconds since the session starts.

```text
session time = (event timestamp − session start timestamp) / 1000
```

A click 24,000 milliseconds after the start therefore appears at 24 seconds.
Both timestamps need to describe the same clock. A clock change or an
incorrect start time on an imported session can shift the apparent match.

## Why recordings need an offset

Speech recognition measures time from the beginning of an audio file.
A terminal recorder measures time from the beginning of its cast. An
**offset** is the difference between the start of that recording and
the start of the session, in seconds.

```text
session time = recording time + offset
```

If a recorder starts three seconds into a session, a phrase five seconds
into the file belongs at eight seconds. If the recorder starts three
seconds early, the offset is −3 and the same phrase belongs at two seconds.

### Audio

Testimony treats the microphone recording from `testimony record` as
starting at zero. For an external recording, `transcribe -audio` uses
`ffprobe` to read the file’s `creation_time` and compares it with the
session start. If the tool or timestamp is unavailable, the default
offset is zero.

The converted `audio.wav` has a companion file, `audio.offset.json`,
which preserves the offset for later transcriptions. An explicit `-offset`
overrides the calculation and updates an existing companion file. With
no companion file, a correction to a session’s own recording applies
only to that run.

### Terminal output

`testimony import` uses the cast header’s timestamp, which has whole-second
precision. A missing timestamp gives an offset of zero. The importer
timestamps each group of terminal output at its first fragment.
A newline, a pause of at least 250 milliseconds, a span of one second,
or the record size limit starts a new group. A slowly printed line can
therefore appear at several points on the timeline. An explicit
`-offset` applies to that import.

### Checking the match

A file’s creation time can differ from the start of the recording. A
spoken phrase paired with a visible action gives an independent check.
If both happen together and the terminal output appears a second late,
subtracting one second from the cast offset brings them together. The
[transcription guide](../how-to/transcribe-a-recording.md#fix-a-wrong-clock-offset)
and [terminal guide](../how-to/record-a-terminal-session.md#fix-a-wrong-clock-offset)
show how to correct each clock.

## Why a click can appear under an earlier sentence

People often describe an action just before or after they perform it.
Speech recognition also estimates where sentences start and end. The
Markdown report allows for both by extending each speech entry’s time
range by **2.5 seconds on either side**. The `report -window` option
controls this margin.

For example, Alice’s sentence at 22 seconds ends at 28 seconds. Its
default range is 19.5 to 30.5 seconds, including both endpoints. The
second click on **Save** at 24 seconds falls inside. The first click,
at 19 seconds, belongs to the preceding sentence.

If ranges overlap, the report assigns the action to the first matching
speech entry in time order. Each action appears once. Actions outside
every range stand alone. In the browser, **Nearby actions** uses the
selected sentence’s own range, so an action can appear beside more than
one sentence as you move between them.

## What word timings add

WhisperX can supply a start time for each word as well as the boundaries
of a speech segment. The transcript and timeline retain these extra times
when available. The report and browser match actions to **whole speech
segments**. A word such as “this” does not determine which click appears
beside a sentence. The match shows proximity in time. The recording and
the participant’s words help a reviewer decide what they mean.
