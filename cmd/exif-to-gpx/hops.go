package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/johannespostler/exif-to-gpx/internal/exifgps"
)

// validModes are the track modes accepted by --mode and --hop-mode.
var validModes = map[string]bool{"street": true, "flight": true, "straight": true}

// hop overrides the track mode for the legs that fall in a timeframe.
//
// Times are camera wall-clock times (what the photo's EXIF shows), stored as
// UTC so they compare without any timezone conversion.
type hop struct {
	mode       string
	start, end time.Time
	// Precision the user typed each bound with (minute or second). Photo times
	// are truncated to it before comparing, so a bound read off a photo to the
	// minute counts as that photo rather than as "a few seconds before it".
	startPrec, endPrec time.Duration
}

// hopFlags collects repeated --hop-mode flags.
type hopFlags []hop

func (h *hopFlags) String() string { return fmt.Sprint(len(*h), " hops") }

func (h *hopFlags) Set(s string) error {
	parsed, err := parseHop(s)
	if err != nil {
		return err
	}
	*h = append(*h, parsed)
	return nil
}

// parseHop parses "MODE,START,END", e.g. "flight,2024-06-01T14:00,16:30".
func parseHop(s string) (hop, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 3 {
		return hop{}, fmt.Errorf("want MODE,START,END (e.g. flight,2024-06-01T14:00,16:30)")
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	h := hop{mode: parts[0]}
	if !validModes[h.mode] {
		return hop{}, fmt.Errorf("invalid mode %q (want street, flight, or straight)", h.mode)
	}

	var err error
	if h.start, h.startPrec, err = parseHopTime(parts[1]); err != nil {
		return hop{}, err
	}

	// END may be a bare time of day, which takes START's date — or the day
	// after, if that would put it before START (an overnight crossing).
	endStr := parts[2]
	timeOnly := !strings.Contains(endStr, "-")
	if timeOnly {
		endStr = h.start.Format("2006-01-02") + "T" + endStr
	}
	if h.end, h.endPrec, err = parseHopTime(endStr); err != nil {
		return hop{}, err
	}
	if timeOnly && h.end.Before(h.start) {
		h.end = h.end.AddDate(0, 0, 1)
	}
	if h.end.Before(h.start) {
		return hop{}, fmt.Errorf("END %s is before START %s", parts[2], parts[1])
	}
	return h, nil
}

func parseHopTime(s string) (time.Time, time.Duration, error) {
	s = strings.Replace(s, " ", "T", 1)
	if t, err := time.Parse("2006-01-02T15:04:05", s); err == nil {
		return t, time.Second, nil
	}
	if t, err := time.Parse("2006-01-02T15:04", s); err == nil {
		return t, time.Minute, nil
	}
	return time.Time{}, 0, fmt.Errorf("invalid time %q (want YYYY-MM-DDTHH:MM[:SS])", s)
}

// wallClock returns t's clock reading as a UTC time, discarding its zone.
func wallClock(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
}

// covers reports whether the leg between photos taken at a and b overlaps the
// hop's timeframe. Merely touching it (a bound equal to a photo's time) does
// not count, so a hop bounded by two photos covers exactly the legs between
// them and not the neighbouring ones.
func (h hop) covers(a, b time.Time) bool {
	return a.Truncate(h.endPrec).Before(h.end) && b.Truncate(h.startPrec).After(h.start)
}

// legModes returns the mode for each leg of the track — leg i runs from
// photos[i] to photos[i+1] — and, per hop, how many legs it covers. Legs take
// defaultMode unless a hop covers them; where hops overlap, the later flag
// wins. Legs touching a photo without a timestamp never match a hop.
func legModes(photos []exifgps.Photo, defaultMode string, hops []hop) (modes []string, matched []int) {
	matched = make([]int, len(hops))
	if len(photos) < 2 {
		return nil, matched
	}
	modes = make([]string, len(photos)-1)
	for i := range modes {
		modes[i] = defaultMode
		a, b := photos[i], photos[i+1]
		if !a.HasTime || !b.HasTime {
			continue
		}
		for j, h := range hops {
			if h.covers(wallClock(a.Time), wallClock(b.Time)) {
				modes[i] = h.mode
				matched[j]++
			}
		}
	}
	return modes, matched
}
