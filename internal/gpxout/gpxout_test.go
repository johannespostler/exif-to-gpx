package gpxout

import (
	"strings"
	"testing"
	"time"

	"github.com/tkrajina/gpxgo/gpx"

	"github.com/johannespostler/exif-to-gpx/internal/exifgps"
	"github.com/johannespostler/exif-to-gpx/internal/route"
)

func TestBuildProducesWaypointsAndTrack(t *testing.T) {
	photos := []exifgps.Photo{
		{Path: "a/one.jpg", Lat: 47.26, Lon: 11.39, Time: time.Unix(1000, 0), HasTime: true},
		{Path: "a/two.jpg", Lat: 47.27, Lon: 11.40, Time: time.Unix(2000, 0), HasTime: true},
	}
	track := []route.Point{{Lat: 47.26, Lon: 11.39}, {Lat: 47.27, Lon: 11.40}}

	g := Build(photos, track, "test track")
	if len(g.Waypoints) != 2 {
		t.Fatalf("want 2 waypoints, got %d", len(g.Waypoints))
	}
	if len(g.Tracks) != 1 || len(g.Tracks[0].Segments) != 1 || len(g.Tracks[0].Segments[0].Points) != 2 {
		t.Fatalf("unexpected track structure: %+v", g.Tracks)
	}

	xml, err := g.ToXml(gpx.ToXmlParams{Version: "1.1", Indent: true})
	if err != nil {
		t.Fatal(err)
	}
	s := string(xml)
	for _, want := range []string{"<wpt", "<trk>", "one.jpg", "two.jpg"} {
		if !strings.Contains(s, want) {
			t.Errorf("GPX missing %q\n%s", want, s)
		}
	}
}
