//go:build go1.26

package twooffive

import (
	"bytes"
	"testing"

	"github.com/boombuler/barcode/internal/scantest"
)

// Scan tests render each test case to a PNG and decode it with an
// external scanner. See package scantest for how BARCODE_SCANNERS
// selects the scanners.
//
// Only interleaved 2 of 5 is scanned: no supported scanner reads
// standard (non-interleaved) 2 of 5.

type scanTest struct {
	name string
	data string
	// identifier is the symbology identifier, when it isn't "]I0".
	identifier string
}

var scanTests = []scanTest{
	{name: "text", data: "0123456789"},
	// GS1 General Specifications R25.0, Figure 7.9.1-2: check digit 9,
	// reported as "]I1".
	{name: "checksum", data: withCheckSum("37610425002123456"), identifier: "]I1"},
}

// withCheckSum returns AddCheckSum(s), and panics on error.
func withCheckSum(s string) string {
	c, err := AddCheckSum(s)
	if err != nil {
		panic(err)
	}
	return c
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.ITF)
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode(tt.data, true)
			if err != nil {
				t.Fatalf("Encode(%q, true): %v", tt.data, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q, true).Content() = %q, want %q", tt.data, content, tt.data)
			}
			wantID := tt.identifier
			if wantID == "" {
				wantID = "]I0"
			}

			img := scantest.WritePNG(t, bc)
			for _, sc := range scanners {
				t.Run(sc.Name, func(t *testing.T) {
					got, err := sc.Scan(t, img)
					if err != nil {
						t.Fatalf("%s: %v", sc.Name, err)
					}
					if !bytes.Equal(got.Data, []byte(tt.data)) {
						t.Errorf("%s: decoded %q (% x), want %q (% x)", sc.Name, got.Data, got.Data, tt.data, tt.data)
					}
					// Not every scanner reports an identifier.
					if got.Identifier != "" && got.Identifier != wantID {
						t.Errorf("%s: identifier = %q, want %q", sc.Name, got.Identifier, wantID)
					}
				})
			}
		})
	}
}
