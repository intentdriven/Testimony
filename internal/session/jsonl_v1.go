//go:build !goexperiment.jsonv2

package session

// The original encoding/json allocates a new decode state per Unmarshal.
const reuseShortRowDecoder = true
