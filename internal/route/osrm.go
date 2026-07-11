package route

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// OSRM routes points along the street network using an OSRM server.
//
// Note: the public demo server (router.project-osrm.org) only has the driving
// profile loaded; walking/cycling require a self-hosted OSRM instance.
type OSRM struct {
	BaseURL string       // e.g. https://router.project-osrm.org
	Profile string       // OSRM profile segment: driving | foot | bike
	Client  *http.Client // optional; defaults to a 30s-timeout client

	// MaxCoords caps coordinates per request; longer routes are chunked with a
	// one-point overlap so the segments join. Defaults to 100.
	MaxCoords int
}

type osrmResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Routes  []struct {
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"` // [lon, lat]
		} `json:"geometry"`
	} `json:"routes"`
}

// Route snaps the points to streets and returns the full routed polyline.
func (o OSRM) Route(ctx context.Context, points []Point) ([]Point, error) {
	if len(points) < 2 {
		out := make([]Point, len(points))
		copy(out, points)
		return out, nil
	}

	client := o.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	maxCoords := o.MaxCoords
	if maxCoords < 2 {
		maxCoords = 100
	}
	profile := o.Profile
	if profile == "" {
		profile = "driving"
	}
	base := strings.TrimRight(o.BaseURL, "/")

	var out []Point
	for start := 0; start < len(points)-1; start += maxCoords - 1 {
		end := start + maxCoords
		if end > len(points) {
			end = len(points)
		}
		leg, err := o.requestLeg(ctx, client, base, profile, points[start:end])
		if err != nil {
			return nil, err
		}
		// Drop the first point of subsequent legs to avoid duplicating the join.
		if start > 0 && len(leg) > 0 {
			leg = leg[1:]
		}
		out = append(out, leg...)
	}
	return out, nil
}

func (o OSRM) requestLeg(ctx context.Context, client *http.Client, base, profile string, points []Point) ([]Point, error) {
	coords := make([]string, len(points))
	for i, p := range points {
		coords[i] = strconv.FormatFloat(p.Lon, 'f', -1, 64) + "," +
			strconv.FormatFloat(p.Lat, 'f', -1, 64)
	}

	u := fmt.Sprintf("%s/route/v1/%s/%s", base, profile, strings.Join(coords, ";"))
	q := url.Values{}
	q.Set("overview", "full")
	q.Set("geometries", "geojson")
	u += "?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OSRM request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OSRM returned HTTP %d", resp.StatusCode)
	}

	var r osrmResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("decode OSRM response: %w", err)
	}
	if r.Code != "Ok" || len(r.Routes) == 0 {
		return nil, fmt.Errorf("OSRM: %s (%s)", r.Code, r.Message)
	}

	geo := r.Routes[0].Geometry.Coordinates
	leg := make([]Point, len(geo))
	for i, c := range geo {
		if len(c) < 2 {
			return nil, fmt.Errorf("OSRM: malformed coordinate")
		}
		leg[i] = Point{Lon: c[0], Lat: c[1]}
	}
	return leg, nil
}
