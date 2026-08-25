package tracking

import (
	"time"

	"github.com/wyw14/cry-123/internal/ephemeris"
	"github.com/wyw14/cry-123/internal/guider"
)

type TimelinePoint struct {
	Target    ephemeris.Instant `json:"target"`
	Frame     ephemeris.Instant `json:"frame"`
	Delta     time.Duration     `json:"delta"`
	Aligned   bool              `json:"aligned"`
	Tolerance time.Duration     `json:"tolerance"`
}

func AlignFrame(utcLabel string, frame guider.Frame, tolerance time.Duration) (TimelinePoint, error) {
	target, err := ephemeris.ParseUTCLabel(utcLabel)
	if err != nil {
		return TimelinePoint{}, err
	}
	frameInstant := frame.Instant(utcLabel)
	delta := ephemeris.Difference(frameInstant, target)
	if delta < 0 {
		delta = -delta
	}
	return TimelinePoint{Target: target, Frame: frameInstant, Delta: delta, Aligned: ephemeris.SameInstant(frameInstant, target, tolerance), Tolerance: tolerance}, nil
}

func TimelineContinuous(points []TimelinePoint, maximumGap time.Duration) bool {
	for index := 1; index < len(points); index++ {
		gap := time.Duration(points[index].Target.TAINanos - points[index-1].Target.TAINanos)
		if gap < 0 || gap > maximumGap {
			return false
		}
	}
	return true
}
