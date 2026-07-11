// Package exifgps extracts GPS coordinates and capture time from image EXIF data.
package exifgps

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

// ErrNoGPS is returned when an image has no usable GPS coordinates.
var ErrNoGPS = errors.New("no GPS data in EXIF")

// Photo is a geotagged image.
type Photo struct {
	Path    string
	Lat     float64
	Lon     float64
	Time    time.Time // capture time (DateTimeOriginal); zero if unavailable
	HasTime bool
}

// Extract reads GPS coordinates and capture time from the image at path.
// It returns ErrNoGPS if the image carries no coordinates.
func Extract(path string) (Photo, error) {
	f, err := os.Open(path)
	if err != nil {
		return Photo{}, err
	}
	defer f.Close()

	x, err := exif.Decode(f)
	if err != nil {
		return Photo{}, fmt.Errorf("decode EXIF: %w", err)
	}

	lat, lon, err := x.LatLong()
	if err != nil {
		return Photo{}, ErrNoGPS
	}
	// (0,0) is Null Island — effectively always a default/garbage value rather
	// than a genuine photo location, so treat it as missing GPS.
	if lat == 0 && lon == 0 {
		return Photo{}, ErrNoGPS
	}

	p := Photo{Path: path, Lat: lat, Lon: lon}
	if t, err := x.DateTime(); err == nil {
		p.Time = t
		p.HasTime = true
	}
	return p, nil
}
