// Package examples contains the synthetic evidence distributed with Testimony.
package examples

import "embed"

// Sample includes the six text inputs and two synthetic recordings. The CLI
// builds the timeline and report even if they exist in the source checkout.
//
//go:embed sample-session/manifest.json sample-session/transcript.jsonl sample-session/interactions.jsonl
//go:embed sample-session/findings.jsonl sample-session/tests.jsonl sample-session/refs.jsonl
//go:embed sample-media/audio.wav sample-media/screen.webm
var Sample embed.FS
