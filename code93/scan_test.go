//go:build go1.26

package code93

import (
	"bytes"
	"testing"

	"github.com/boombuler/barcode/internal/scantest"
)

// Scan tests render each test case to a PNG and decode it with an
// external scanner. See package scantest for how BARCODE_SCANNERS
// selects the scanners.

type scanTest struct {
	name      string
	data      string
	fullASCII bool
}

var scanTests = []scanTest{
	{name: "text", data: "CODE 93"},
	// Lower case is drawn as shift pairs, which scanners decode.
	{name: "full-ascii", data: "Hello, World!", fullASCII: true},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.Code93)
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			// Scanners require both check characters.
			bc, err := Encode(tt.data, true, tt.fullASCII)
			if err != nil {
				t.Fatalf("Encode(%q, true, %v): %v", tt.data, tt.fullASCII, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q, true, %v).Content() = %q, want %q", tt.data, tt.fullASCII, content, tt.data)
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
				})
			}
		})
	}
}
