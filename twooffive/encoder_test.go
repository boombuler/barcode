package twooffive

import (
	"image/color"
	"testing"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/internal/imagetest"
)

func Test_AddCheckSum(t *testing.T) {
	if sum, err := AddCheckSum("1234567"); err != nil || sum != "12345670" {
		t.Fail()
	}
	if sum, err := AddCheckSum("1"); err != nil || sum != "17" {
		t.Errorf("AddCheckSum(1) = %q, %v", sum, err)
	}
	if sum, err := AddCheckSum("1456995111617"); err != nil || sum != "14569951116176" {
		t.Errorf("AddCheckSum(GTIN) = %q, %v", sum, err)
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
	testEncode(true, "12345670", "101011101000101011100011101110100010100011101000111000101010101000111000111011101")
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
