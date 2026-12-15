//go:build go1.26

package aztec

import (
	"bytes"
	"strings"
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
	// The example text of ISO/IEC 24778:2008 Annex G.
	{name: "text", data: "Code 2D!"},
	// Text, punctuation and numbers together: the two-byte punctuation
	// codes (CR LF, ". ", ", " and ": "), and a double quote.
	{name: "mixed", data: `Order "A12" has 3 items, 4.50 each. Total: 13.50` + "\r\n"},
	// Bytes outside the text modes should be read back as the original bytes.
	{name: "binary", data: "\x00\x7f\x80\xff"},
	// The largest symbol, 151x151.
	{name: "size/largest", data: strings.Repeat("0123456789", 360)},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.Aztec)
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode([]byte(tt.data), DEFAULT_EC_PERCENT, DEFAULT_LAYERS)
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
