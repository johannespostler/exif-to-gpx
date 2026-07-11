// Command exif-to-gpx reads a directory of geotagged photos and writes a GPX
// file with a marker per photo and a track connecting them. The track can be
// snapped to OSM streets (via OSRM), drawn as great-circle flight arcs, or as
// straight segments.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/johannespostler/exif-to-gpx/internal/exifgps"
	"github.com/johannespostler/exif-to-gpx/internal/gpxout"
	"github.com/johannespostler/exif-to-gpx/internal/route"
	"github.com/johannespostler/exif-to-gpx/internal/scan"
)

// osrmProfiles maps user-facing profile names to OSRM URL segments.
var osrmProfiles = map[string]string{
	"walking": "foot",
	"cycling": "bike",
	"driving": "driving",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// parseArgs parses flags that may be interspersed with positional arguments,
// which the stdlib flag package does not support on its own. It returns the
// collected positional arguments.
func parseArgs(args []string) ([]string, error) {
	var positional []string
	for {
		if err := flag.CommandLine.Parse(args); err != nil {
			return nil, err
		}
		rest := flag.Args()
		if len(rest) == 0 {
			return positional, nil
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

func run() error {
	var (
		output    = flag.String("output", "track.gpx", "output GPX file path")
		mode      = flag.String("mode", "street", "track mode: street | flight | straight")
		profile   = flag.String("profile", "walking", "routing profile: walking | cycling | driving")
		recursive = flag.Bool("recursive", true, "scan subdirectories")
		osrmURL   = flag.String("osrm-url", "https://router.project-osrm.org", "OSRM server base URL")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: exif-to-gpx [flags] <image-dir>\n\nFlags:\n")
		flag.PrintDefaults()
	}

	// The stdlib flag package stops parsing at the first positional argument, so
	// `exif-to-gpx <dir> --flag` would silently ignore the flags. Permute the
	// arguments so flags and the directory work in any order.
	positional, err := parseArgs(os.Args[1:])
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return fmt.Errorf("expected a single image directory, got %d: %v", len(positional), positional)
	}

	dir := "."
	if len(positional) == 1 {
		dir = positional[0]
	}

	if _, ok := osrmProfiles[*profile]; !ok {
		return fmt.Errorf("invalid --profile %q (want walking, cycling, or driving)", *profile)
	}

	// 1. Discover images.
	files, err := scan.Images(dir, *recursive)
	if err != nil {
		return fmt.Errorf("scanning %s: %w", dir, err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no JPEG/TIFF images found in %s", dir)
	}

	// 2. Extract GPS + time, skipping non-geotagged photos.
	var photos []exifgps.Photo
	for _, f := range files {
		p, err := exifgps.Extract(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", f, err)
			continue
		}
		if !p.HasTime {
			fmt.Fprintf(os.Stderr, "warn %s: no timestamp, ordering by filename\n", f)
		}
		photos = append(photos, p)
	}
	if len(photos) == 0 {
		return fmt.Errorf("no geotagged photos found in %s", dir)
	}

	// 3. Order by capture time; fall back to filename order when time is absent.
	sort.SliceStable(photos, func(i, j int) bool {
		a, b := photos[i], photos[j]
		if a.HasTime && b.HasTime && !a.Time.Equal(b.Time) {
			return a.Time.Before(b.Time)
		}
		return a.Path < b.Path
	})

	// 4. Build the track polyline according to the chosen mode.
	points := make([]route.Point, len(photos))
	for i, p := range photos {
		points[i] = route.Point{Lat: p.Lat, Lon: p.Lon}
	}

	track, err := buildTrack(*mode, *osrmURL, osrmProfiles[*profile], points)
	if err != nil {
		return err
	}

	// 5. Serialize.
	g := gpxout.Build(photos, track, "exif-to-gpx "+*mode+" track")
	if err := gpxout.Write(g, *output); err != nil {
		return fmt.Errorf("writing %s: %w", *output, err)
	}

	fmt.Printf("wrote %s: %d markers, %d track points (%s mode)\n",
		*output, len(photos), len(track), *mode)
	return nil
}

func buildTrack(mode, osrmURL, osrmProfile string, points []route.Point) ([]route.Point, error) {
	ctx := context.Background()
	switch mode {
	case "straight":
		return route.Straight{}.Route(ctx, points)
	case "flight":
		return route.Flight{}.Route(ctx, points)
	case "street":
		r := route.OSRM{BaseURL: osrmURL, Profile: osrmProfile}
		track, err := r.Route(ctx, points)
		if err != nil {
			// Per design: fall back to straight segments on routing failure.
			fmt.Fprintf(os.Stderr, "warn: street routing failed (%v); falling back to straight segments\n", err)
			return route.Straight{}.Route(ctx, points)
		}
		return track, nil
	default:
		return nil, fmt.Errorf("invalid --mode %q (want street, flight, or straight)", mode)
	}
}
