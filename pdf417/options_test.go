package pdf417

import (
	"reflect"
	"strings"
	"testing"
)

func TestEncodeWithOptionsErrors(t *testing.T) {
	tests := []struct {
		name string
		data string
		opts []Option
	}{
		{"no options", "A", nil},
		{"no level", "A", []Option{WithColumns(3)}},
		{"no columns", "A", []Option{Level(2)}},
		{"level below 0", "A", []Option{Level(-1), WithColumns(3)}},
		{"level above 8", "A", []Option{Level(9), WithColumns(3)}},
		{"0 columns", "A", []Option{Level(2), WithColumns(0)}},
		{"31 columns", "A", []Option{Level(2), WithColumns(31)}},
		{"unknown compaction", "A", []Option{Level(2), WithColumns(3), Compaction(2)}},
		// 88 data codewords need 91 rows in 1 column.
		{"more than 90 rows", strings.Repeat("a", 104), []Option{Level(0), WithColumns(1), CompactionByte}},
		// 400 data codewords at level 8 need 30x31 = 930 codewords.
		{"more than 928 codewords", strings.Repeat("a", 478), []Option{Level(8), WithColumns(30), CompactionByte}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := EncodeWithOptions(tt.data, tt.opts...); err == nil {
				t.Errorf("EncodeWithOptions(%q, %v) succeeded, want an error", tt.data, tt.opts)
			}
		})
	}
}

func TestEncodeWithOptionsSize(t *testing.T) {
	data := strings.Repeat("PDF417 ", 8)
	for c := 1; c <= maxCols; c++ {
		code, err := EncodeWithOptions(data, Level(2), WithColumns(c))
		if err != nil {
			t.Fatalf("EncodeWithOptions(%d columns): %v", c, err)
		}
		bounds := code.Bounds()
		if want := (c+4)*17 + 1; bounds.Dx() != want {
			t.Errorf("%d columns: width %d, want %d", c, bounds.Dx(), want)
		}
		if rows := bounds.Dy() / optionModuleHeight; bounds.Dy()%optionModuleHeight != 0 || rows < minRows || rows > maxOptionRows {
			t.Errorf("%d columns: height %d, want 3 to 90 rows of %d", c, bounds.Dy(), optionModuleHeight)
		}
	}
}

func TestEncodeWithOptionsLastWins(t *testing.T) {
	got, err := EncodeWithOptions("PDF417", Level(1), WithColumns(5), CompactionByte, Level(4), WithColumns(9), CompactionAuto)
	if err != nil {
		t.Fatal(err)
	}
	want, err := EncodeWithOptions("PDF417", Level(4), WithColumns(9))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("repeated options give a different symbol to the last ones alone")
	}
}

func TestCompactionByte(t *testing.T) {
	tests := []struct {
		data string
		want []int
	}{
		// Numeric and text data stay in Byte Compaction.
		{"000000", []int{latch_to_byte, 80, 679, 659, 264, 288}},
		{"AB", []int{latch_to_byte_padded, 'A', 'B'}},
		{"A", []int{latch_to_byte_padded, 'A'}},
	}
	for _, tt := range tests {
		got, err := compact(tt.data, CompactionByte)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("compact(%q, CompactionByte) = %v, want %v", tt.data, got, tt.want)
		}
	}
}
