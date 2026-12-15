//go:build go1.26

package codabar

import (
	"bytes"
	"testing"

	"github.com/boombuler/barcode/internal/scantest"
)

// Scan tests render each test case to a PNG and decode it with an
// external scanner. See package scantest for how BARCODE_SCANNERS
// selects the scanners.

type scanTest struct {
	name string
	data string
}

var scanTests = []scanTest{
	{name: "text", data: "A40156B"},
	// Every data character, between different start and stop characters.
	{name: "charset", data: "C0123456789-$:/.+D"},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.Codabar)
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode(tt.data)
			if err != nil {
				t.Fatalf("Encode(%q): %v", tt.data, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q).Content() = %q, want %q", tt.data, content, tt.data)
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
