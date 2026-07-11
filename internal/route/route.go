// Package route turns an ordered list of photo locations into a track polyline.
//
// Three strategies are provided:
//   - Straight: direct segments between consecutive points.
//   - Flight:   great-circle interpolated arcs (for air/sea travel).
//   - OSRM:     street-snapped routing via an OSRM server.
package route

import (
	"context"
	"math"
)

// Point is a geographic coordinate in decimal degrees.
type Point struct {
	Lat float64
	Lon float64
}

// Router builds a track polyline that connects the given ordered points.
type Router interface {
	Route(ctx context.Context, points []Point) ([]Point, error)
}

// Straight connects points with direct segments (the points themselves).
type Straight struct{}

// Route returns the points unchanged.
func (Straight) Route(_ context.Context, points []Point) ([]Point, error) {
	out := make([]Point, len(points))
	copy(out, points)
	return out, nil
}

// Flight connects points with great-circle arcs, adding intermediate points so
// long legs curve correctly on a map. StepKm controls the interpolation spacing.
type Flight struct {
	StepKm float64
}

// Route interpolates a great-circle arc between each consecutive pair.
func (f Flight) Route(_ context.Context, points []Point) ([]Point, error) {
	step := f.StepKm
	if step <= 0 {
		step = 50
	}
	if len(points) < 2 {
		out := make([]Point, len(points))
		copy(out, points)
		return out, nil
	}

	var out []Point
	out = append(out, points[0])
	for i := 0; i < len(points)-1; i++ {
		a, b := points[i], points[i+1]
		d := haversineKm(a, b)
		n := int(math.Ceil(d / step))
		for j := 1; j <= n; j++ {
			out = append(out, slerp(a, b, float64(j)/float64(n)))
		}
	}
	return out, nil
}

const earthRadiusKm = 6371.0

func haversineKm(a, b Point) float64 {
	lat1, lon1 := rad(a.Lat), rad(a.Lon)
	lat2, lon2 := rad(b.Lat), rad(b.Lon)
	dlat, dlon := lat2-lat1, lon2-lon1
	h := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dlon/2)*math.Sin(dlon/2)
	return earthRadiusKm * 2 * math.Asin(math.Min(1, math.Sqrt(h)))
}

// slerp returns the point at fraction t along the great-circle arc from a to b.
func slerp(a, b Point, t float64) Point {
	lat1, lon1 := rad(a.Lat), rad(a.Lon)
	lat2, lon2 := rad(b.Lat), rad(b.Lon)

	d := 2 * math.Asin(math.Sqrt(
		math.Sin((lat2-lat1)/2)*math.Sin((lat2-lat1)/2)+
			math.Cos(lat1)*math.Cos(lat2)*math.Sin((lon2-lon1)/2)*math.Sin((lon2-lon1)/2)))
	if d == 0 {
		return a
	}
	A := math.Sin((1-t)*d) / math.Sin(d)
	B := math.Sin(t*d) / math.Sin(d)
	x := A*math.Cos(lat1)*math.Cos(lon1) + B*math.Cos(lat2)*math.Cos(lon2)
	y := A*math.Cos(lat1)*math.Sin(lon1) + B*math.Cos(lat2)*math.Sin(lon2)
	z := A*math.Sin(lat1) + B*math.Sin(lat2)
	return Point{
		Lat: deg(math.Atan2(z, math.Sqrt(x*x+y*y))),
		Lon: deg(math.Atan2(y, x)),
	}
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }
