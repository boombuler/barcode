//go:build go1.26

package scantest

import (
	"cmp"
	"errors"
	"slices"
	"testing"
)

type fakeDecoder struct{}

func (fakeDecoder) decode(*testing.T, string) (Result, error) { return Result{}, nil }

// fakeScanners holds one scanner that is found, one that is missing and
// reads QR Code only, and one that reads nothing.
var fakeScanners = []entry{
	{"found", func(*testing.T, Format) (decoder, error) { return fakeDecoder{}, nil }},
	{"missing", func(_ *testing.T, f Format) (decoder, error) {
		if f != QRCode {
			return nil, errUnsupported
		}
		return nil, errors.New("missing: not found in $PATH")
	}},
	{"other", func(*testing.T, Format) (decoder, error) { return nil, errUnsupported }},
}

func TestFind(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		unset  bool
		format Format // QRCode when zero
		// want lists the scanners found, with "!" after an unavailable one.
		want    []string
		wantErr bool
	}{
		{name: "unset", unset: true, want: []string{"found", "missing!"}},
		{name: "auto", value: "auto", want: []string{"found", "missing!"}},
		{name: "all", value: "all", wantErr: true},
		{name: "all/unsupported left out", value: "all", format: PDF417, want: []string{"found"}},
		{name: "none", value: "none"},
		{name: "names", value: "found, other", want: []string{"found"}},
		{name: "names/missing", value: "found,missing", wantErr: true},
		{name: "empty", value: "", wantErr: true},
		{name: "empty name", value: "found,", wantErr: true},
		{name: "unknown", value: "found,zbar", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := find(t, fakeScanners, cmp.Or(tt.format, QRCode), tt.value, !tt.unset)
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Fatalf("find(%q) error = %v, want error: %v", tt.value, err, tt.wantErr)
			}
			var got []string
			for _, s := range found {
				name := s.Name
				if s.err != nil {
					name += "!"
				}
				got = append(got, name)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("find(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
