//go:build go1.26

// Package scantest provides support for testing decoding of barcodes.
//
// External barcode scanners are used to increase confidence that the
// encoded data can be read in the real world.
//
// By default, all scanners that are found with a supported version
// are enabled. A scanner that doesn't support a barcode format is
// skipped. Scans are skipped when [testing.Short] returns true.
//
// Skipped scanners report the reason when running tests with verbose output.
//
// # Environment Variables
//
// The BARCODE_SCANNERS environment variable configures which scanners
// are used by tests.
//
//   - auto (or unset): uses all scanners; skips missing or old versions
//   - all: requires all scanners; fails when one is missing or too old
//   - none: uses no scanners; skips all scans
//   - comma-separated list of scanner names: requires the listed scanners
//
// # Supported Scanners
//
//   - zxing: scans with ZXingReader from the [zxing-cpp] project.
//   - zbar: scans with zbarimg from the [ZBar] project.
//   - dmtx: scans Data Matrix with dmtxread from the [dmtx-utils] project.
//
// [zxing-cpp]: https://github.com/zxing-cpp/zxing-cpp
// [ZBar]: https://github.com/mchehab/zbar
// [dmtx-utils]: https://github.com/dmtx/dmtx-utils
package scantest

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/boombuler/barcode"
)

// Format is a symbology that scanners read.
type Format int

const (
	QRCode Format = iota + 1
	PDF417
	DataMatrix
	Aztec
	Codabar
	// Code39 strictly reads without expanding full ASCII shift pairs.
	Code39
	// Code39FullASCII reads and expands full ASCII shift pairs.
	Code39FullASCII
	Code93
	EAN8
	EAN13
	ITF // Interleaved 2 of 5
	Code128
)

// env is the environment variable that selects the scanners.
const env = "BARCODE_SCANNERS"

// errUnsupported is returned when a scanner doesn't read the format.
var errUnsupported = errors.New("format not supported")

// decoder decodes the single symbol in a PNG.
type decoder interface {
	decode(t *testing.T, img string) (Result, error)
}

// entry registers a scanner under its BARCODE_SCANNERS name.
type entry struct {
	name   string
	lookup func(t *testing.T, f Format) (decoder, error)
}

// scanners is every known scanner.
var scanners = []entry{
	{"zxing", lookupZXing},
	{"zbar", lookupZBar},
	{"dmtx", lookupDmtx},
}

// Scanner is an external scanner that reads a Format.
type Scanner struct {
	Name string

	dec decoder // nil when err is set
	err error   // why the scanner is unavailable
}

// Result is what a scanner decoded from a symbol.
type Result struct {
	// Data is the decoded content.
	Data []byte
	// Identifier is the symbology identifier, such as "]d2". It is empty
	// when the scanner doesn't report one.
	Identifier string
}

// Scan decodes the single symbol in img.
//
// It skips t when the scanner is unavailable.
func (s Scanner) Scan(t *testing.T, img string) (Result, error) {
	t.Helper()
	if s.err != nil {
		t.Skip(s.err)
	}
	return s.dec.decode(t, img)
}

// Find returns the scanners that BARCODE_SCANNERS selects for f.
//
// It fails t when the variable is invalid or a required scanner is
// unavailable, and skips t under -short or when no scanner can be
// used.
func Find(t *testing.T, f Format) []Scanner {
	t.Helper()
	if testing.Short() {
		t.Skip("scans skipped under -short")
	}
	v, set := os.LookupEnv(env)
	found, err := find(t, scanners, f, v, set)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(found, func(s Scanner) bool { return s.err == nil }) {
		t.Skip("no scanners available")
	}
	return found
}

// find applies the BARCODE_SCANNERS value v to the scanners in reg.
//
// A scanner that is enabled but unavailable is returned with its
// error, or fails find when it is required.
func find(t *testing.T, reg []entry, f Format, v string, set bool) ([]Scanner, error) {
	t.Helper()
	opts, err := parseEnv(reg, v, set)
	if err != nil {
		return nil, err
	}
	var found []Scanner
	var errs []error
	for _, e := range reg {
		o := opts[e.name]
		if !o.Enabled {
			continue
		}
		dec, err := e.lookup(t, f)
		switch {
		case errors.Is(err, errUnsupported):
			continue
		case err != nil && !o.Optional:
			errs = append(errs, fmt.Errorf("%s requires %s: %v", env, e.name, err))
			continue
		case err != nil:
			t.Log(err) // report why scanner isn't enabled
		}
		found = append(found, Scanner{Name: e.name, dec: dec, err: err})
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return found, nil
}

// options define how a test uses a scanner.
type options struct {
	// Enabled is true when the scanner is used.
	Enabled bool
	// Optional is true when a scanner can be skipped if not available.
	Optional bool
}

// parseEnv returns the options for each scanner in reg that the
// BARCODE_SCANNERS value v enables.
func parseEnv(reg []entry, v string, set bool) (map[string]options, error) {
	if !set {
		v = "auto"
	}
	var known []string
	for _, e := range reg {
		known = append(known, e.name)
	}
	usage := "want auto, all, none or a comma-separated list of: " + strings.Join(known, ", ")

	opts := make(map[string]options)
	switch v {
	case "auto", "all":
		for _, name := range known {
			opts[name] = options{Enabled: true, Optional: v != "all"}
		}
		return opts, nil
	case "none":
		return nil, nil
	}
	for name := range strings.SplitSeq(v, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("%s: empty scanner name in %q; %s", env, v, usage)
		}
		if !slices.Contains(known, name) {
			return nil, fmt.Errorf("%s: unknown scanner %q in %q; %s", env, name, v, usage)
		}
		opts[name] = options{Enabled: true}
	}
	return opts, nil
}

// EncodePNG renders bc as a PNG for a scanner to read.
func EncodePNG(bc barcode.Barcode) ([]byte, error) {
	// Minimum width of a module (X) is up to application to
	// decide based on equipment for producing and reading
	// symbols. In our case, the scanner is the main constraint.
	const moduleWidth = 4 // px
	// Minimum margin is the same irrespective of symbology so
	// scanning isn't dependent on implementation of quiet zones.
	const margin = 10 * moduleWidth // px

	b := bc.Bounds()
	scaled, err := barcode.Scale(bc,
		b.Dx()*moduleWidth,
		b.Dy()*moduleWidth)
	if err != nil {
		return nil, err
	}
	sb := scaled.Bounds()
	img := image.NewRGBA(image.Rect(0, 0, sb.Dx()+2*margin, sb.Dy()+2*margin))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(img, sb.Sub(sb.Min).Add(image.Pt(margin, margin)), scaled, sb.Min, draw.Src)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WritePNG encodes bc with [EncodePNG], writes the result to a file
// in t.ArtifactDir, and returns the path name of the file.
//
// When t fails, it logs the name of the file.
func WritePNG(t *testing.T, bc barcode.Barcode) string {
	t.Helper()
	data, err := EncodePNG(bc)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	img := filepath.Join(t.ArtifactDir(), "barcode.png")
	if err := os.WriteFile(img, data, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("scan image: %s (kept by go test -artifacts)", img)
		}
	})
	return img
}

// version is a scanner's major.minor.patch version.
type version [3]int

func (v version) String() string {
	return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
}

// checkVersion returns an error when v is older than the tested version.
func checkVersion(name string, v, tested version) error {
	if slices.Compare(v[:], tested[:]) < 0 {
		return fmt.Errorf("%s: version %v is older than tested (%v)", name, v, tested)
	}
	return nil
}
