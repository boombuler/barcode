//go:build go1.26

package code39

import (
	"bytes"
	"testing"

	"github.com/boombuler/barcode/internal/scantest"
)

// Scan tests render each test case to a PNG and decode it with an
// external scanner. See package scantest for how BARCODE_SCANNERS
// selects the scanners.

type scanTest struct {
	name     string
	data     string
	checksum bool
	// want is the decoded symbol characters, when they aren't data.
	want string
}

var scanTests = []scanTest{
	{name: "text", data: "HELLO WORLD"},
	// ANSI/HIBC 2.6-2016, §4.3.1 Figure 2 and §4.3.2 Figure 6.
	{name: "hibc/primary", data: "+A123BJC5D6E71", checksum: true, want: "+A123BJC5D6E71G"},
	{name: "hibc/secondary", data: "+$$52001510X3G", checksum: true, want: "+$$52001510X3GD"},
}

var fullASCIIScanTests = []scanTest{
	// Every full ASCII shift class.
	{name: "shift-classes", data: "a+b=c\r\n"},
}

func TestScan(t *testing.T) {
	runScanTests(t, scantest.Code39, false, scanTests)
}

func TestScanFullASCII(t *testing.T) {
	runScanTests(t, scantest.Code39FullASCII, true, fullASCIIScanTests)
}

func runScanTests(t *testing.T, format scantest.Format, fullASCII bool, tests []scanTest) {
	scanners := scantest.Find(t, format)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode(tt.data, tt.checksum, fullASCII)
			if err != nil {
				t.Fatalf("Encode(%q, %v, %v): %v", tt.data, tt.checksum, fullASCII, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q, %v, %v).Content() = %q, want %q", tt.data, tt.checksum, fullASCII, content, tt.data)
			}
			want := tt.want
			if want == "" {
				want = tt.data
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
				})
			}
		})
	}
}
