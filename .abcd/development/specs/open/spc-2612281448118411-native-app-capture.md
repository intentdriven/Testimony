---
id: spc-2612281448118411
slug: native-app-capture
intent: itd-7
origin: researcher-authored
production_mode: hand-written
---
# Study the Mac and iPhone Apps, Not Just the Web Ones

## Summary

Product plan from the existing intent. The acceptance criteria belong to [itd-7](../../intents/planned/itd-7-native-app-capture.md).

## Stop conditions

Stop before a new platform toolchain, access to a device, or a new media format without approval. Treat each platform as unverified until its own timing trial.

## Design

### Calibrate visual evidence from native applications

Treat macOS, simulator and physical device input as separate ways to record a target application. Measure offset against a known marker on each. Store the evidence channel in the manifest and attach locally extracted frames to ambiguous utterances. Keep transcript-only reports useful independently of frame availability.

## Footprint

- packages: internal/timeline, internal/report, internal/record, internal/session, internal/analyze
- tests: Establish transcript-only reports, Calibrate capture paths and label the evidence channel, Resolve and check a cited frame locally.

## Steps

1. Establish transcript-only reports
   - packages: internal/timeline, internal/report
   - tests: Use a fixture without interaction events. Verify audible statements retain their timestamps and no click is fabricated.
   - needs: none
2. Calibrate capture paths and label the evidence channel
   - packages: internal/record, internal/session
   - tests: Measure a known visual and spoken cue on each approved platform. Require an explicit correction when the device clock cannot be aligned.
   - needs: 1
3. Resolve and check a cited frame locally
   - packages: internal/analyze, internal/report
   - tests: Request a timestamped frame, distinguish it from an event and preserve an unresolved referent when the frame does not establish the control.
   - needs: 2
