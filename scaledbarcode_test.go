package barcode_test

import (
	"testing"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
)

func TestScale1DRejectsNonPositiveHeight(t *testing.T) {
	code, err := code128.Encode("12345")
	if err != nil {
		t.Fatal(err)
	}
	for _, height := range []int{0, -1, -100} {
		if scaled, err := barcode.Scale(code, 300, height); err == nil {
			t.Errorf("Scale(code, 300, %d) = bounds %v, want error", height, scaled.Bounds())
		}
	}
	if _, err := barcode.Scale(code, 300, 100); err != nil {
		t.Errorf("Scale(code, 300, 100) returned error: %v", err)
	}
}
