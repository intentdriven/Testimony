package session

import (
	"math"
	"strconv"
)

// MaxClockSeconds bounds session-relative times at input and display.
const MaxClockSeconds = 1e9

// Clock renders a signed MM:SS timestamp. Round before choosing a sign so
// times just before zero never display as -00:00. Adding 0.5 by hand also
// rounds the representable value just below half a second up to one.
func Clock(sec float64) string {
	if math.IsNaN(sec) || math.Abs(sec) > MaxClockSeconds {
		return "--:--"
	}
	seconds := int64(math.Round(sec))
	var buf [12]byte // sign, up to eight minute digits, colon, two seconds digits
	stamp := buf[:0]
	if seconds < 0 {
		stamp = append(stamp, '-')
		seconds = -seconds
	}
	if seconds < 600 {
		stamp = append(stamp, '0')
	}
	stamp = strconv.AppendInt(stamp, seconds/60, 10)
	stamp = append(stamp, ':', '0'+byte(seconds%60/10), '0'+byte(seconds%10))
	return string(stamp)
}

// FormatOffset reports the signed seconds applied to a recording. Keep
// two decimal places for ordinary offsets and preserve finer corrections.
func FormatOffset(seconds float64) string {
	precision := -1
	if math.Round(seconds*100)/100 == seconds {
		precision = 2
	}
	sign := "+"
	if math.Signbit(seconds) {
		sign = "-"
	}
	return sign + strconv.FormatFloat(math.Abs(seconds), 'f', precision, 64) + "s"
}
