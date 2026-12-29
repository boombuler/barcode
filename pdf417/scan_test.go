package pdf417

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
	name  string
	data  string
	level byte
}

var scanTests = []scanTest{
	// Examples from the specifications.
	// The standard leaves the layout to the encoder, so they are not checked here.
	{name: "spec/ISO-Figure1", data: "PDF417 Symbology Standard", level: 1}, // ISO/IEC 15438:2015 §5.2.1
	{name: "spec/ISO-5.4.2.2", data: "PDF417", level: 2},                    // text compaction example
	{name: "spec/ISO-5.4.4.2", data: "00246812345678", level: 2},            // numeric compaction example
	{name: "spec/AIM-Figure1", data: "AIM USA  PA", level: 1},               // AIM USA PDF417 §2.1
	// AIM USA PDF417 Appendix B. The library's symbol matches the figure
	// module for module, so it is a golden test candidate.
	{name: "spec/AIM-FigureB1", data: "AIM USA\r\n634 Alpha Drive\r\nPittsburgh, PA 15238", level: 2},

	// Text compaction sub-mode transitions.
	{name: "text/upper", data: "HELLO WORLD", level: 2}, // initial sub-mode, no latches
	{name: "text/upper-to-lower-latch", data: "hello world", level: 2},
	{name: "text/lower-to-upper-shift", data: "iPhone", level: 2},
	{name: "text/upper-to-mixed-latch", data: "AB-12", level: 2},
	{name: "text/mixed-to-upper-latch", data: "A1B", level: 2},
	{name: "text/mixed-to-lower-latch", data: "a1b", level: 2},
	{name: "text/upper-punct-shift", data: "A;B", level: 2},
	{name: "text/lower-punct-shift", data: "a;b", level: 2},
	{name: "text/mixed-punct-shift", data: "1;A", level: 2}, // shift, because the next character isn't punctuation
	{name: "text/mixed-to-punct-latch", data: "1((", level: 2},
	// Leaving punctuation. 39d842a, which is not in any release, dropped the
	// continue after the upper latch, losing the next character.
	{name: "text/punct-latch-leave", data: "1((A", level: 2},
	{name: "text/json", data: `{"a":[1,2],"b":3}`, level: 2},
	// Leaves punctuation through the odd-length pad, where 29 is the upper
	// latch, then a byte shift. Present since dbbaa13 (v1.0.0).
	{name: "text/punct-leave-padding", data: "0;;;;\x80abcdefghij", level: 2},

	// Numeric compaction.
	{name: "numeric/between-text", data: "ABC1234567890123DEF", level: 2},        // 13 digits: the shortest run that latches
	{name: "numeric/50-digits", data: strings.Repeat("1234567890", 5), level: 2}, // more than one 44-digit chunk

	// Byte compaction.
	{name: "byte/sixpack", data: "\x00\x01\x02\x80\xfe\xff", level: 2},    // latch 924
	{name: "byte/padded", data: "\x00\x01\x02\x80\xfe\xff\x7f", level: 2}, // latch 901
	{name: "byte/shift", data: "ABCDE\x01FGHIJ", level: 2},                // shift 913
	{name: "byte/utf8", data: "héllo wörld", level: 2},

	// The lowest and highest security levels.
	{name: "level/0", data: "Security level", level: 0},
	{name: "level/8", data: "Security level", level: 8},

	// The smallest symbol. ISO/IEC 15438:2015 §5.2.1 requires at least 3 rows.
	{name: "dims/min-rows", data: "A", level: 0},
}

func TestScan(t *testing.T) {
	scanners := scantest.Find(t, scantest.PDF417)
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := Encode(tt.data, tt.level)
			if err != nil {
				t.Fatalf("Encode(%q, %d): %v", tt.data, tt.level, err)
			}
			if content := bc.Content(); content != tt.data {
				t.Errorf("Encode(%q, %d).Content() = %q, want %q", tt.data, tt.level, content, tt.data)
			}

			img := scantest.WritePNG(t, bc)
			for _, sc := range scanners {
				t.Run(sc.Name, func(t *testing.T) {
					got, err := sc.Scan(t, img)
					if err != nil {
						t.Errorf("%s: %v", sc.Name, err)
					}
					if !bytes.Equal(got.Data, []byte(tt.data)) {
						t.Errorf("decoded %q (% x), want %q (% x)", got.Data, got.Data, tt.data, tt.data)
					}
				})
			}
		})
	}
}

var optionScanTests = []struct {
	name string
	data string
	opts []Option
}{
	{name: "columns/1", data: "PDF417", opts: []Option{Level(2), WithColumns(1)}},
	{name: "columns/30", data: "PDF417 Symbology Standard", opts: []Option{Level(2), WithColumns(30)}},
	{name: "rows/90", data: strings.Repeat("a", 103), opts: []Option{Level(0), WithColumns(1), CompactionByte}},

	{name: "byte/sixpack", data: "PDF417", opts: []Option{Level(2), WithColumns(3), CompactionByte}},
	{name: "byte/padded", data: "héllo wörld", opts: []Option{Level(2), WithColumns(3), CompactionByte}},
	{name: "byte/numeric", data: strings.Repeat("1234567890", 5), opts: []Option{Level(2), WithColumns(3), CompactionByte}},

	// A Croatian payment slip (HUB3), which requires 9 columns, level 4
	// and Byte Compaction.
	{
		name: "byte/hub3",
		data: "HRVHUB30\nEUR\n000000000012345\n\n\n\nČokolada Šećer d.o.o.\nĐakovačka 1\n31000 Osijek\nHR1210010051863000160\nHR00\n123-2026\nOTHR\nPlaćanje računa 123\n",
		opts: []Option{Level(4), WithColumns(9), CompactionByte},
	},
}

func TestScanWithOptions(t *testing.T) {
	scanners := scantest.Find(t, scantest.PDF417)
	for _, tt := range optionScanTests {
		t.Run(tt.name, func(t *testing.T) {
			bc, err := EncodeWithOptions(tt.data, tt.opts...)
			if err != nil {
				t.Fatalf("EncodeWithOptions(%q, %v): %v", tt.data, tt.opts, err)
			}
			img := scantest.WritePNG(t, bc)
			for _, sc := range scanners {
				t.Run(sc.Name, func(t *testing.T) {
					got, err := sc.Scan(t, img)
					if err != nil {
						t.Errorf("%s: %v", sc.Name, err)
					}
					if !bytes.Equal(got.Data, []byte(tt.data)) {
						t.Errorf("decoded %q (% x), want %q (% x)", got.Data, got.Data, tt.data, tt.data)
					}
				})
			}
		})
	}
}
