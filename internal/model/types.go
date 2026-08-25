package model

import "time"

type Direction string

const (
	Clockwise        Direction = "clockwise"
	CounterClockwise Direction = "counter_clockwise"
)

type Axis string

const (
	Azimuth  Axis = "azimuth"
	Altitude Axis = "altitude"
)

type Pointing struct {
	Azimuth  float64 `json:"azimuth"`
	Altitude float64 `json:"altitude"`
	Revision string  `json:"revision"`
}

type MotionPlan struct {
	ID            string    `json:"id"`
	Generation    int64     `json:"generation"`
	Direction     Direction `json:"direction"`
	StartAzimuth  float64   `json:"start_azimuth"`
	TargetAzimuth float64   `json:"target_azimuth"`
	Travel        float64   `json:"travel"`
	CableAngle    float64   `json:"cable_angle"`
	Revision      string    `json:"revision"`
	CreatedAt     time.Time `json:"created_at"`
}

type Feedback struct {
	Axis       Axis      `json:"axis"`
	Generation int64     `json:"generation"`
	Position   float64   `json:"position"`
	AtTarget   bool      `json:"at_target"`
	ReceivedAt time.Time `json:"received_at"`
}

type OperationResult struct {
	OperationID string `json:"operation_id"`
	State       string `json:"state"`
	Revision    string `json:"revision"`
	Message     string `json:"message,omitempty"`
}

type WeatherEvidence struct {
	Epoch        int64     `json:"epoch"`
	WindMPS      float64   `json:"wind_mps"`
	Rain         bool      `json:"rain"`
	Humidity     float64   `json:"humidity"`
	Safe         bool      `json:"safe"`
	Policy       string    `json:"policy_revision"`
	ObservedAt   time.Time `json:"observed_at"`
	ValidThrough time.Time `json:"valid_through"`
}

type Event struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Revision  string         `json:"revision"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}
