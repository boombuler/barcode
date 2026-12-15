//go:build go1.26

package ean

import (
	"bytes"
	"testing"

	"github.com/boombuler/barcode/internal/scantest"
)

// Scan tests render each test case to a PNG and decode it with an
// external scanner. See package scantest for how BARCODE_SCANNERS
// selects the scanners.

type scanTest struct {
	name   string
	format scantest.Format
	data   string
	// want is the number with the check digit that Encode adds.
	want string
}

var scanTests = []scanTest{
	{name: "ean8", format: scantest.EAN8, data: "5512345", want: "55123457"},
	{name: "ean13", format: scantest.EAN13, data: "590123412345", want: "5901234123457"},
}

func TestScan(t *testing.T) {
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			scanners := scantest.Find(t, tt.format)
			bc, err := Encode(tt.data)
			if err != nil {
				t.Fatalf("Encode(%q): %v", tt.data, err)
			}
			if content := bc.Content(); content != tt.want {
				t.Errorf("Encode(%q).Content() = %q, want %q", tt.data, content, tt.want)
			}

			img := scantest.WritePNG(t, bc)
			for _, sc := range scanners {
				t.Run(sc.Name, func(t *testing.T) {
					got, err := sc.Scan(t, img)
					if err != nil {
						t.Fatalf("%s: %v", sc.Name, err)
					}
					if !bytes.Equal(got.Data, []byte(tt.want)) {
						t.Errorf("%s: decoded %q (% x), want %q (% x)", sc.Name, got.Data, got.Data, tt.want, tt.want)
					}
				})
			}
		})
	}
}
