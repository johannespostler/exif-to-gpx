package route

import (
	"context"
	"math"
	"testing"
)

func TestStraightPassthrough(t *testing.T) {
	in := []Point{{1, 2}, {3, 4}}
	out, err := Straight{}.Route(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0] != in[0] || out[1] != in[1] {
		t.Fatalf("straight altered points: %+v", out)
	}
}

func TestFlightInterpolatesAndKeepsEndpoints(t *testing.T) {
	in := []Point{{47.26, 11.39}, {48.14, 11.58}} // Innsbruck -> Munich, ~100km
	out, err := Flight{StepKm: 25}.Route(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) <= 2 {
		t.Fatalf("expected interpolated points, got %d", len(out))
	}
	if out[0] != in[0] {
		t.Errorf("first point changed: %+v", out[0])
	}
	last := out[len(out)-1]
	if math.Abs(last.Lat-in[1].Lat) > 1e-6 || math.Abs(last.Lon-in[1].Lon) > 1e-6 {
		t.Errorf("last point not endpoint: %+v want %+v", last, in[1])
	}
}
