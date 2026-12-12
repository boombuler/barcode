//go:build go1.26

package code128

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
	// want is the decoded content, when it isn't data.
	want string
	// identifier is the symbology identifier, when it isn't "]C0".
	identifier string
}

var scanTests = []scanTest{
	{name: "text", data: "Hello, World!"},
	// Switches between code sets A, B and C, with an odd digit after the
	// digit pairs.
	{name: "code-sets", data: "\x01Ab1234567c\x02"},

	// GS1 General Specifications R25.0, Figure 7.8.6.2-2.
	{
		name:       "gs1",
		data:       string(FNC1) + "8005000365" + string(FNC1) + "10123456",
		want:       "8005000365\x1d10123456",
		identifier: "]C1",
	},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.Code128)
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode(tt.data)
			if err != nil {
				t.Fatalf("Encode(%q): %v", tt.data, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q).Content() = %q, want %q", tt.data, content, tt.data)
			}
			want := tt.want
			if want == "" {
				want = tt.data
			}
			wantID := tt.identifier
			if wantID == "" {
				// No leading FNC1, so not GS1 ("]C1").
				wantID = "]C0"
			}

			img := scantest.WritePNG(t, bc)
			for _, sc := range scanners {
				t.Run(sc.Name, func(t *testing.T) {
					got, err := sc.Scan(t, img)
					if err != nil {
						t.Fatalf("%s: %v", sc.Name, err)
					}
					if !bytes.Equal(got.Data, []byte(want)) {
						t.Errorf("%s: decoded %q (% x), want %q (% x)", sc.Name, got.Data, got.Data, want, want)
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
