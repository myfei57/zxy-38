package temp

import "time"

// RoutePoint is a planned checkpoint on the route, in planned order.
type RoutePoint struct {
	StopID      string    `json:"stop_id"`
	Planned     int       `json:"planned"`
	At          time.Time `json:"at"`
	Description string    `json:"description,omitempty"`
}

// Segment is the slice of the temperature curve attributed to one checkpoint.
type Segment struct {
	Point    RoutePoint `json:"point"`
	From     time.Time  `json:"from"`
	To       time.Time  `json:"to"`
	Readings []Reading  `json:"readings"`
}

// Correlate attributes every reading of a curve to the checkpoint whose
// recorded time is the earliest one not before the reading. Every checkpoint
// produces a segment, so a skipped stop leaves a visible hole in the report.
func Correlate(readings []Reading, points []RoutePoint) []Segment {
	segments := make([]Segment, 0, len(points))
	for i, point := range points {
		from := time.Time{}
		if i > 0 {
			from = points[i-1].At
		}
		segment := Segment{Point: point, From: from, To: point.At}
		for _, reading := range readings {
			if !reading.At.Before(from) && !reading.At.After(point.At) {
				segment.Readings = append(segment.Readings, reading)
			}
		}
		segments = append(segments, segment)
	}
	// Readings after the last checkpoint belong to the final segment.
	if len(points) > 0 && len(segments) > 0 {
		tail := &segments[len(segments)-1]
		for _, reading := range readings {
			if reading.At.After(tail.To) {
				tail.Readings = append(tail.Readings, reading)
			}
		}
	}
	return segments
}

// CoveredPoints returns the planned indexes that actually appear in segments.
func CoveredPoints(segments []Segment) []int {
	covered := make([]int, 0, len(segments))
	for _, segment := range segments {
		covered = append(covered, segment.Point.Planned)
	}
	return covered
}
