// Package gpxout builds and serializes a GPX document from photos and a track.
package gpxout

import (
	"os"
	"path/filepath"

	"github.com/tkrajina/gpxgo/gpx"

	"github.com/johannespostler/exif-to-gpx/internal/exifgps"
	"github.com/johannespostler/exif-to-gpx/internal/route"
)

// Build assembles a GPX document: one waypoint per photo (marker) plus a single
// track built from the routed polyline.
func Build(photos []exifgps.Photo, track []route.Point, trackName string) *gpx.GPX {
	g := &gpx.GPX{Creator: "exif-to-gpx"}

	for _, p := range photos {
		// gpxgo v1.4.0 does not expose <link>, so the file path is stored in
		// the waypoint comment/description for viewers to display.
		wpt := gpx.GPXPoint{
			Point:       gpx.Point{Latitude: p.Lat, Longitude: p.Lon},
			Name:        filepath.Base(p.Path),
			Comment:     p.Path,
			Description: p.Path,
		}
		if p.HasTime {
			wpt.Timestamp = p.Time
		}
		g.Waypoints = append(g.Waypoints, wpt)
	}

	seg := gpx.GPXTrackSegment{}
	for _, pt := range track {
		seg.Points = append(seg.Points, gpx.GPXPoint{
			Point: gpx.Point{Latitude: pt.Lat, Longitude: pt.Lon},
		})
	}
	g.Tracks = append(g.Tracks, gpx.GPXTrack{
		Name:     trackName,
		Segments: []gpx.GPXTrackSegment{seg},
	})

	return g
}

// Write serializes g as indented GPX XML to path.
func Write(g *gpx.GPX, path string) error {
	data, err := g.ToXml(gpx.ToXmlParams{Version: "1.1", Indent: true})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
