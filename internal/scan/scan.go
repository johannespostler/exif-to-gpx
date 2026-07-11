// Package scan walks a directory for supported image files.
package scan

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// supported holds the file extensions this tool can read EXIF from (JPEG/TIFF).
var supported = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".tif":  true,
	".tiff": true,
}

// Images returns the paths of supported image files under root, sorted.
// When recursive is false, only the top-level directory is scanned.
func Images(root string, recursive bool) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if !recursive && path != root {
				return fs.SkipDir
			}
			return nil
		}
		if supported[strings.ToLower(filepath.Ext(path))] {
			out = append(out, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}
