//go:build go1.26

package qr

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boombuler/barcode/internal/scantest"
)

// Scan tests render each test case to a PNG and decode it with an
// external scanner. See package scantest for how BARCODE_SCANNERS
// selects the scanners.

type scanTest struct {
	name  string
	data  string
	level ErrorCorrectionLevel
	mode  Encoding
}

var scanTests = []scanTest{
	// Each encoding mode.
	{name: "mode/numeric", data: "0123456789", level: M, mode: Numeric},
	{name: "mode/alphanumeric", data: "HELLO WORLD $%*+-./:", level: M, mode: AlphaNumeric},
	{name: "mode/unicode", data: "Hello, World!", level: M, mode: Unicode},
	{name: "mode/auto", data: "ABC123abc", level: M, mode: Auto},

	// Unicode mode writes the bytes with no ECI header.
	{name: "bytes/utf8", data: "héllo wörld ✓", level: M, mode: Unicode},
	{name: "bytes/binary", data: "\x00\x01\x02\x80\xfe\xff", level: M, mode: Unicode},
	// Without an ECI header, readers guess the character set of bytes that
	// aren't UTF-8. zbarimg tries Shift JIS: "h\xe9llo" reads as "h幨lo".
	{name: "bytes/shift-jis", data: "\x8a\xbf\x8e\x9a", level: M, mode: Unicode}, // 漢字
	{name: "bytes/latin1", data: "h\xe9llo", level: M, mode: Unicode},

	// Each error correction level.
	{name: "level/L", data: "Error correction", level: L, mode: Auto},
	{name: "level/M", data: "Error correction", level: M, mode: Auto},
	{name: "level/Q", data: "Error correction", level: Q, mode: Auto},
	{name: "level/H", data: "Error correction", level: H, mode: Auto},

	// A version large enough to carry version information and several alignment patterns.
	{name: "version/large", data: strings.Repeat("The quick brown fox. ", 50), level: L, mode: Unicode},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.QRCode)
	artifacts := t.ArtifactDir()

	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode(tt.data, tt.level, tt.mode)
			if err != nil {
				t.Fatalf("Encode(%q, %v, %v): %v", tt.data, tt.level, tt.mode, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q, %v, %v).Content() = %q, want %q", tt.data, tt.level, tt.mode, content, tt.data)
			}

			pngData, err := scantest.EncodePNG(bc)
			if err != nil {
				t.Fatalf("EncodePNG: %v", err)
			}
			pngPath := filepath.Join(artifacts, strings.ReplaceAll(tt.name, "/", "_")+".png")
			if err := os.WriteFile(pngPath, pngData, 0o644); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if t.Failed() {
					t.Logf("Encode(%q, %v, %v)\nscan image: %s (kept by go test -artifacts)",
						tt.data, tt.level, tt.mode, pngPath)
				}
			}()

			for _, sc := range scanners {
				t.Run(sc.Name, func(t *testing.T) {
					got, err := sc.Scan(t, pngPath)
					if err == nil && !bytes.Equal(got, []byte(tt.data)) {
						err = fmt.Errorf("decoded %q (% x), want %q (% x)", got, got, tt.data, tt.data)
					}
					if err != nil {
						t.Errorf("%s: %v", sc.Name, err)
					}
				})
			}
		})
	}
}
