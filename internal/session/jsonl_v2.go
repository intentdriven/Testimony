//go:build goexperiment.jsonv2

package session

// The v2 implementation already reuses state in Unmarshal. Routing lines
// through a separate streaming decoder adds a copy and a second buffer.
const reuseShortRowDecoder = false
