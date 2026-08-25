package ephemeris

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

type Instant struct {
	UTCLabel string `json:"utc_label"`
	TAINanos int64  `json:"tai_nanos"`
	Scale    string `json:"scale"`
}

const taiOffsetSeconds = int64(37)

var latestLeapBoundary = time.Date(2017, time.January, 1, 0, 0, 0, 0, time.UTC)

func taiOffsetAt(at time.Time) int64 {
	if at.Before(latestLeapBoundary) {
		return taiOffsetSeconds - 1
	}
	return taiOffsetSeconds
}

func FromUTC(at time.Time) Instant {
	utc := at.UTC()
	return Instant{
		UTCLabel: utc.Format(time.RFC3339Nano),
		TAINanos: utc.UnixNano() + taiOffsetAt(utc)*int64(time.Second),
		Scale:    "TAI",
	}
}

func ParseUTCLabel(label string) (Instant, error) {
	if strings.Contains(label, ":60") {
		parts := strings.Split(label, ":60")
		if len(parts) != 2 {
			return Instant{}, errors.New("invalid leap second label")
		}
		base, err := time.Parse("2006-01-02T15:04", parts[0])
		if err != nil {
			return Instant{}, err
		}
		suffix := strings.TrimSuffix(parts[1], "Z")
		fraction := int64(0)
		if strings.HasPrefix(suffix, ".") {
			digits := strings.TrimPrefix(suffix, ".")
			for len(digits) < 9 {
				digits += "0"
			}
			if len(digits) > 9 {
				digits = digits[:9]
			}
			fraction, err = strconv.ParseInt(digits, 10, 64)
			if err != nil {
				return Instant{}, err
			}
		}
		continuous := base.UTC().Add(time.Minute)
		return Instant{UTCLabel: label, TAINanos: continuous.UnixNano() + taiOffsetAt(base.UTC())*int64(time.Second) + fraction, Scale: "TAI"}, nil
	}
	at, err := time.Parse(time.RFC3339Nano, label)
	if err != nil {
		return Instant{}, err
	}
	return FromUTC(at), nil
}

func Difference(a Instant, b Instant) time.Duration {
	return time.Duration(a.TAINanos - b.TAINanos)
}

func SameInstant(a Instant, b Instant, tolerance time.Duration) bool {
	delta := Difference(a, b)
	if delta < 0 {
		delta = -delta
	}
	return delta <= tolerance
}
