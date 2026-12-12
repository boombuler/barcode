//go:build go1.26

package datamatrix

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
	// want is the decoded content, when it isn't data.
	want string
	// identifier is the symbology identifier, when it isn't "]d1".
	identifier string
}

var scanTests = []scanTest{
	{name: "ascii/text", data: "Hello, World!"},
	// Extended ASCII should be read back as the original bytes.
	{name: "ascii/upper-shift", data: "\x00\x7f\x80\xff"},

	// Ensure correct layout of larger symbols that might lack sufficient unit test coverage.
	{name: "size/64x64", data: strings.Repeat("The quick brown fox. ", 12)},
	{name: "size/144x144", data: strings.Repeat("0123456789", 300)},

	// GS1 DataMatrix Guideline Example 2.
	{
		name:       "gs1/example-2",
		data:       string([]byte{FNC1}) + "01095011010209171719050810ABCD1234" + string([]byte{FNC1}) + "2110",
		want:       "01095011010209171719050810ABCD1234\x1d2110",
		identifier: "]d2",
	},
	// FNC1 (0xE8) should be treated as ASCII group separator if
	// not the first or second character, or part of a structure
	// append sequence.
	{name: "gs1/fnc1-as-gs", data: "ab\xe8cd"},
	// A literal GS should not be treated as FNC1.
	{name: "gs1/leading-gs", data: "\x1d0109501101020917"},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.DataMatrix)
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
				// Plain Data Matrix: no leading FNC1, so not GS1 ("]d2").
				wantID = "]d1"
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
					if got.Identifier != wantID {
						t.Errorf("%s: identifier = %q, want %q", sc.Name, got.Identifier, wantID)
					}
				})
			}
		})
	}
}
