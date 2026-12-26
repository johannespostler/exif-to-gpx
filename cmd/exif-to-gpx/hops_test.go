package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/johannespostler/exif-to-gpx/internal/exifgps"
)

func photoAt(clock string) exifgps.Photo {
	t, err := time.ParseInLocation("2006-01-02T15:04:05", "2024-06-01T"+clock, time.FixedZone("CEST", 2*3600))
	if err != nil {
		panic(err)
	}
	return exifgps.Photo{Time: t, HasTime: true}
}

func mustHop(t *testing.T, s string) hop {
	t.Helper()
	h, err := parseHop(s)
	if err != nil {
		t.Fatalf("parseHop(%q): %v", s, err)
	}
	return h
}

func TestParseHop(t *testing.T) {
	h := mustHop(t, "flight,2024-06-01T14:00,2024-06-01 16:30:15")
	if h.mode != "flight" || h.startPrec != time.Minute || h.endPrec != time.Second {
		t.Errorf("unexpected hop: %+v", h)
	}
	if want := time.Date(2024, 6, 1, 16, 30, 15, 0, time.UTC); !h.end.Equal(want) {
		t.Errorf("end = %v, want %v", h.end, want)
	}

	// Bare end time takes the start's date...
	h = mustHop(t, "flight,2024-06-01T14:00,16:30")
	if want := time.Date(2024, 6, 1, 16, 30, 0, 0, time.UTC); !h.end.Equal(want) {
		t.Errorf("end = %v, want %v", h.end, want)
	}
	// ...or the next day for an overnight hop.
	h = mustHop(t, "flight,2024-06-01T22:00,06:30")
	if want := time.Date(2024, 6, 2, 6, 30, 0, 0, time.UTC); !h.end.Equal(want) {
		t.Errorf("end = %v, want %v", h.end, want)
	}

	for _, bad := range []string{
		"flight,2024-06-01T14:00",                  // missing END
		"ferry,2024-06-01T14:00,16:30",             // unknown mode
		"flight,14:00,16:30",                       // START needs a date
		"flight,2024-06-01T14:00,2024-05-31T16:30", // END before START
	} {
		if _, err := parseHop(bad); err == nil {
			t.Errorf("parseHop(%q): expected error", bad)
		}
	}
}

func TestLegModes(t *testing.T) {
	// Road, road, [ferry with one photo on board], road.
	photos := []exifgps.Photo{
		photoAt("13:40:10"),
		photoAt("13:50:23"), // last photo before boarding
		photoAt("15:00:00"), // on the ferry
		photoAt("16:20:45"), // first photo after landing
		photoAt("16:40:00"),
	}
	want := []string{"street", "flight", "flight", "street"}

	for name, spec := range map[string]string{
		"times read off the bounding photos":   "flight,2024-06-01T13:50,16:20",
		"exact photo times":                    "flight,2024-06-01T13:50:23,16:20:45",
		"rough ferry schedule between photos":  "flight,2024-06-01T14:00,16:00",
		"window inside one leg spills nowhere": "flight,2024-06-01T14:10,15:30",
	} {
		got, matched := legModes(photos, "street", []hop{mustHop(t, spec)})
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
		if matched[0] != 2 {
			t.Errorf("%s: matched %d legs, want 2", name, matched[0])
		}
	}

	// A hop with no photos inside still claims the leg that spans it.
	got, _ := legModes(photos, "street", []hop{mustHop(t, "straight,2024-06-01T13:42,13:45")})
	if want := []string{"straight", "street", "street", "street"}; !reflect.DeepEqual(got, want) {
		t.Errorf("gap hop: got %v, want %v", got, want)
	}

	// Outside the trip: nothing matches.
	got, matched := legModes(photos, "street", []hop{mustHop(t, "flight,2024-06-02T14:00,16:00")})
	if want := []string{"street", "street", "street", "street"}; !reflect.DeepEqual(got, want) || matched[0] != 0 {
		t.Errorf("no-match hop: got %v (matched %v)", got, matched)
	}

	// Photos without a timestamp never match.
	untimed := []exifgps.Photo{photoAt("13:50:00"), {}, photoAt("16:20:00")}
	got, _ = legModes(untimed, "street", []hop{mustHop(t, "flight,2024-06-01T13:00,17:00")})
	if want := []string{"street", "street"}; !reflect.DeepEqual(got, want) {
		t.Errorf("untimed: got %v, want %v", got, want)
	}
}
