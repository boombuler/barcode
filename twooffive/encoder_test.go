package twooffive

import (
	"image/color"
	"testing"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/internal/imagetest"
)

func Test_AddCheckSum(t *testing.T) {
	tests := []struct {
		content  string
		checksum string
	}{
		// GS1 General Specifications R26.0 §7.9.1 Table 7-9.
		{"37610425002123456", "9"},
		// GS1 General Specifications R26.0 Figure 5-33.
		{"0950110153001", "0"},
		// Computed.
		{"1234567", "0"},
		{"1", "7"},
		{"1456995111617", "6"},
	}
	for _, tt := range tests {
		want := tt.content + tt.checksum
		if got, err := AddCheckSum(tt.content); err != nil || got != want {
			t.Errorf("AddCheckSum(%q) = %q, %v, want %q", tt.content, got, err, want)
		}
	}

	if _, err := AddCheckSum("1ABC"); err == nil {
		t.Fail()
	}
	if _, err := AddCheckSum(""); err == nil {
		t.Fail()
	}
}

func Test_Encode(t *testing.T) {
	_, err := Encode("FOOBAR", false)
	if err == nil {
		t.Error("\"FOOBAR\" should not be encodable")
	}

	testEncode := func(interleaved bool, txt, testResult string) {
		code, err := Encode(txt, interleaved)
		if err != nil || code == nil {
			t.Fail()
		} else {
			if code.Bounds().Max.X != len(testResult) {
				t.Errorf("%v: length missmatch! %v != %v", txt, code.Bounds().Max.X, len(testResult))
			} else {
				for i, r := range testResult {
					if (code.At(i, 0) == color.Black) != (r == '1') {
						t.Errorf("%v: code missmatch on position %d", txt, i)
					}
				}
			}
		}
	}

	testEncode(false, "12345670", "1101101011101010101110101110101011101110111010101010101110101110111010111010101011101110101010101011101110101011101110101101011")

	const start, stop = "1010", "11101"

	// GS1 General Specifications R26.0 Figure 5-31.
	testEncode(true, "1234", start+
		"111010001010111000"+ // 12
		"111011101000101000"+ // 34
		stop)

	// GS1 General Specifications R26.0 Figure 5-32.
	testEncode(true, "15400141288763", start+
		"111000101000101110"+ // 15
		"101011100010001110"+ // 40
		"100010111011101000"+ // 01
		"100010111010111000"+ // 41
		"100011101010001110"+ // 28
		"111010101110001000"+ // 87
		"100011100011101010"+ // 63
		stop)

	// GS1 General Specifications R26.0 Figure 5-33.
	testEncode(true, "09501101530010", start+
		"101000111011100010"+ // 09
		"111010111000100010"+ // 50
		"111000101010111000"+ // 11
		"100010111011101000"+ // 01
		"111000100011101010"+ // 53
		"101011100011100010"+ // 00
		"111010100010001110"+ // 10
		stop)
}

func TestInterleavedRejectsNonDigits(t *testing.T) {
	// An even byte count does not guarantee a complete pair of digits.
	for _, content := range []string{"é", "12é", "12🙂", "1A", "A1"} {
		if code, err := Encode(content, true); err == nil || code != nil {
			t.Errorf("Encode(%q, true) = (%v, %v), want nil and an error", content, code, err)
		}
	}
}

func TestImage(t *testing.T) {
	imagetest.Run(t, imagetest.Encoder{
		Encode: func() (barcode.Barcode, error) {
			return Encode("1234567890", false)
		},
		EncodeWithColor: func(s barcode.ColorScheme) (barcode.Barcode, error) {
			return EncodeWithColor("1234567890", false, s)
		},
	})
}
