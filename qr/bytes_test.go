package qr

import (
	"bytes"
	"testing"
)

func TestEncodeBytes(t *testing.T) {
	data := []byte{0x00, 0xff, 0x80, 0x41}
	code, err := EncodeBytes(data, H)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal([]byte(code.Content()), data) {
		t.Fatalf("got %x, want %x", code.Content(), data)
	}

	// A version 1-H symbol holds 7 bytes but 17 numeric digits.
	// Eight ASCII digits must therefore use version 2 (25 modules).
	code, err = EncodeBytes([]byte("12345678"), H)
	if err != nil {
		t.Fatal(err)
	}
	if width := code.Bounds().Dx(); width != 25 {
		t.Fatalf("got width %d, want 25 for byte mode", width)
	}

	if _, err := EncodeBytes(make([]byte, 3000), H); err == nil {
		t.Fatal("expected an error for an oversized payload")
	}
}
