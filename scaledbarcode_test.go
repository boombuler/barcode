package barcode_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/boombuler/barcode"
)

type shiftedBarcode struct {
	*image.Paletted
	dimensions byte
}

func (b shiftedBarcode) Content() string { return "test" }
func (b shiftedBarcode) Metadata() barcode.Metadata {
	return barcode.Metadata{Dimensions: b.dimensions}
}

func TestScaleNonZeroBounds(t *testing.T) {
	for _, dims := range []byte{1, 2} {
		src := image.NewPaletted(image.Rect(5, -3, 7, -3+int(dims)), color.Palette{color.White, color.Black})
		src.SetColorIndex(6, -3, 1)
		scaled, err := barcode.Scale(shiftedBarcode{src, dims}, 4, 4)
		if err != nil {
			t.Fatal(err)
		}
		if got := scaled.At(2, 0); got != color.Black {
			t.Errorf("%dD: At(2, 0) = %v, want black", dims, got)
		}
		if got := scaled.(image.PalettedImage).ColorIndexAt(2, 0); got != 1 {
			t.Errorf("%dD: ColorIndexAt(2, 0) = %d, want 1", dims, got)
		}
	}
}
