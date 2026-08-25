package guider

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-123/internal/ephemeris"
)

type Frame struct {
	ID              string  `json:"id"`
	SessionID       string  `json:"session_id"`
	CapturedTAINano int64   `json:"captured_tai_nano"`
	ErrorX          float64 `json:"error_x"`
	ErrorY          float64 `json:"error_y"`
}

func NewFrame(sessionID string, instant ephemeris.Instant, errorX float64, errorY float64) (Frame, error) {
	if sessionID == "" {
		return Frame{}, errors.New("frame session is required")
	}
	return Frame{ID: uuid.NewString(), SessionID: sessionID, CapturedTAINano: instant.TAINanos, ErrorX: errorX, ErrorY: errorY}, nil
}

func NewFrameAt(sessionID string, at time.Time, errorX float64, errorY float64) (Frame, error) {
	return NewFrame(sessionID, ephemeris.FromUTC(at), errorX, errorY)
}

func (frame Frame) Instant(label string) ephemeris.Instant {
	return ephemeris.Instant{UTCLabel: label, TAINanos: frame.CapturedTAINano, Scale: "TAI"}
}

func (frame Frame) Age(now ephemeris.Instant) time.Duration {
	return time.Duration(now.TAINanos - frame.CapturedTAINano)
}

func (frame Frame) Within(limit float64) bool {
	return frame.ErrorX*frame.ErrorX+frame.ErrorY*frame.ErrorY <= limit*limit
}
