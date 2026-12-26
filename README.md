# exif-to-gpx

A Go CLI that reads a directory of geotagged photos, extracts their GPS
coordinates from EXIF, and writes a GPX file containing:

- **a waypoint (`<wpt>`) per photo** — a map marker named after the file, with
  the file path in the comment/description;
- **a track (`<trk>`)** connecting the photos in capture-time order, drawn one
  of three ways.

## Track modes (`--mode`)

| Mode | Description |
| --- | --- |
| `street` *(default)* | Snap the path to the OSM street network via an [OSRM](https://project-osrm.org) server. Falls back to straight segments if routing fails. |
| `flight` | Great-circle arcs between photos — for flights, boats, or any point-to-point travel not on roads. |
| `straight` | Direct segments between photos. No network calls. |

### Mixing modes (`--hop-mode`)

`--mode` applies to the whole trip. To use a different mode for part of it —
a ferry crossing on a road trip, say — add `--hop-mode MODE,START,END`:

```sh
# Road trip with a ferry crossing on 1 June between 14:00 and 16:30
exif-to-gpx --profile driving --hop-mode flight,2024-06-01T14:00,16:30 ./trip
```

- `START` is `YYYY-MM-DDTHH:MM[:SS]`. `END` takes the same form, or just
  `HH:MM[:SS]` to reuse `START`'s date (rolling over to the next day if it
  would otherwise be before `START`, for overnight crossings).
- Times are **camera clock** times, exactly as shown in the photos' EXIF data —
  no timezone conversion.
- Every leg of the track (the stretch between two consecutive photos) that
  overlaps the timeframe uses the hop's mode. So both of these work: the rough
  times of the crossing, or the times of the last photo before and the first
  photo after it. Bounds don't need to be exact; a bound that matches a photo
  to the minute counts as that photo.
- Repeat the flag for several hops. Each applied hop is printed, with the photos
  it runs between, so you can check it landed where you meant.

## Usage

```sh
exif-to-gpx [flags] <image-dir>
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--output` | `track.gpx` | Output GPX file path. |
| `--mode` | `street` | `street` \| `flight` \| `straight`. |
| `--hop-mode` | — | `MODE,START,END`: another mode for part of the trip. Repeatable. See above. |
| `--profile` | `walking` | `walking` \| `cycling` \| `driving` (street mode). |
| `--recursive` | `true` | Scan subdirectories. Pass `--recursive=false` for top-level only. |
| `--osrm-url` | `https://router.project-osrm.org` | OSRM server base URL. |

### Examples

```sh
# Walking tour, street-routed, into tour.gpx
exif-to-gpx --output tour.gpx ./photos

# A flight, no roads
exif-to-gpx --mode flight ./trip

# Offline, straight lines only
exif-to-gpx --mode straight ./photos
```

## Notes & limitations

- **Formats:** JPEG and TIFF only (pure-Go EXIF, no external dependencies).
  HEIC/RAW are not supported.
- **Ordering:** photos are sorted by EXIF `DateTimeOriginal`; photos without a
  timestamp fall back to filename order (a warning is printed).
- **No GPS / Null Island:** photos without coordinates — or at exactly `(0,0)` —
  are skipped with a warning. A run with zero geotagged photos is an error.
- **OSRM public demo:** `router.project-osrm.org` only has the **driving**
  profile loaded, so `walking`/`cycling` route as driving there. For real
  foot/bike routing, point `--osrm-url` at a self-hosted OSRM instance. The
  public demo has no SLA and rate-limits heavy use.

## Development

```sh
go build ./...
go test ./...
```
