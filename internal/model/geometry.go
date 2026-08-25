package model

import "math"

func NormalizeDegrees(value float64) float64 {
	result := math.Mod(value, 360)
	if result < 0 {
		result += 360
	}
	return result
}

func SignedDelta(from float64, to float64) float64 {
	delta := NormalizeDegrees(to) - NormalizeDegrees(from)
	if delta > 180 {
		delta -= 360
	}
	if delta <= -180 {
		delta += 360
	}
	return delta
}

func TravelForDirection(from float64, to float64, direction Direction) float64 {
	clockwise := NormalizeDegrees(to - from)
	if direction == Clockwise {
		return clockwise
	}
	if clockwise == 0 {
		return 0
	}
	return 360 - clockwise
}

func ShortestDirection(from float64, to float64) Direction {
	if SignedDelta(from, to) >= 0 {
		return Clockwise
	}
	return CounterClockwise
}

func Advance(from float64, travel float64, direction Direction) float64 {
	if direction == CounterClockwise {
		travel = -travel
	}
	return NormalizeDegrees(from + travel)
}

func AngularDistance(a float64, b float64) float64 {
	return math.Abs(SignedDelta(a, b))
}

func Clamp(value float64, low float64, high float64) float64 {
	return math.Max(low, math.Min(high, value))
}

func InterpolateAngle(from float64, to float64, ratio float64, direction Direction) float64 {
	return Advance(from, TravelForDirection(from, to, direction)*Clamp(ratio, 0, 1), direction)
}

func MaxAbs(values ...float64) float64 {
	maximum := 0.0
	for _, value := range values {
		if math.Abs(value) > maximum {
			maximum = math.Abs(value)
		}
	}
	return maximum
}
