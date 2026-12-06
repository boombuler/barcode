package barcode_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/boombuler/barcode"
)

type fractionalTestBarcode struct {
	image.Image
}

func (b *fractionalTestBarcode) Content() string {
	return "fractional"
}

func (b *fractionalTestBarcode) Metadata() barcode.Metadata {
	return barcode.Metadata{Dimensions: 2}
}

func TestScale2DFractional(t *testing.T) {
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	fill := color.RGBA{R: 255, G: 0, B: 0, A: 255}

	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.Set(0, 0, black)
	source.Set(1, 0, white)
	source.Set(0, 1, white)
	source.Set(1, 1, black)

	scaled, err := barcode.ScaleWithFill(&fractionalTestBarcode{Image: source}, 7, 5, fill)
	if err != nil {
		t.Fatalf("ScaleWithFill returned an error: %v", err)
	}
	if got := scaled.Bounds(); got != image.Rect(0, 0, 7, 5) {
		t.Fatalf("Bounds() = %v, want %v", got, image.Rect(0, 0, 7, 5))
	}

	tests := []struct {
		x, y int
		want color.Color
	}{
		{0, 0, fill},
		{1, 0, black},
		{3, 0, black},
		{4, 0, white},
		{6, 0, fill},
		{1, 3, white},
		{4, 4, black},
	}
	for _, tc := range tests {
		if got := scaled.At(tc.x, tc.y); got != tc.want {
			t.Errorf("At(%d, %d) = %#v, want %#v", tc.x, tc.y, got, tc.want)
		}
	}
}
