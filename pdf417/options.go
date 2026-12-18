package pdf417

import (
	"errors"
	"fmt"

	"github.com/boombuler/barcode"
)

const (
	// ISO/IEC 15438 allows up to 90 rows and 928 codewords; Encode keeps to 30 rows.
	maxOptionRows = 90
	maxCodewords  = 928

	// ISO/IEC 15438 recommends a row height of at least 3 modules.
	optionModuleHeight = 3
)

// Option configures EncodeWithOptions.
type Option interface {
	apply(cfg *config) error
}

type config struct {
	level      Level
	levelSet   bool
	columns    int
	compaction Compaction
}

// Level is the error correction level, from 0 to 8. The higher the
// level, the more error correction codewords are added.
type Level int

func (l Level) apply(cfg *config) error {
	if l < 0 || l > 8 {
		return fmt.Errorf("invalid level %d", l)
	}
	cfg.level = l
	cfg.levelSet = true
	return nil
}

type columns int

// WithColumns sets the number of data columns, from 1 to 30.
// The number of rows follows from the amount of data.
func WithColumns(n int) Option {
	return columns(n)
}

func (c columns) apply(cfg *config) error {
	if c < 1 || c > maxCols {
		return fmt.Errorf("invalid number of columns %d", c)
	}
	cfg.columns = int(c)
	return nil
}

// Compaction selects how the data is compacted into codewords.
type Compaction int

const (
	// CompactionAuto switches between text, numeric and byte compaction.
	// The implementation may change between releases.
	CompactionAuto Compaction = iota
	// CompactionByte uses Byte Compaction only, so the output is fixed.
	CompactionByte
)

func (c Compaction) apply(cfg *config) error {
	if c != CompactionAuto && c != CompactionByte {
		return fmt.Errorf("invalid compaction %d", c)
	}
	cfg.compaction = c
	return nil
}

// EncodeWithOptions encodes the given data as PDF417 barcode.
//
// The Level and WithColumns options are required. When an option is
// given more than once, the last one is used. Each row is 3 modules high.
func EncodeWithOptions(data string, opts ...Option) (barcode.Barcode, error) {
	var cfg config
	for _, opt := range opts {
		if err := opt.apply(&cfg); err != nil {
			return nil, err
		}
	}
	if !cfg.levelSet {
		return nil, errors.New("level not set")
	}
	if cfg.columns == 0 {
		return nil, errors.New("number of columns not set")
	}

	dataWords, err := compact(data, cfg.compaction)
	if err != nil {
		return nil, err
	}

	sl := securitylevel(cfg.level)
	rows := calculateNumberOfRows(len(dataWords), sl.ErrorCorrectionWordCount(), cfg.columns)
	if rows < minRows {
		rows = minRows
	}
	if rows > maxOptionRows || cfg.columns*rows > maxCodewords {
		return nil, fmt.Errorf("unable to fit data in barcode")
	}

	return newBarcode(data, dataWords, cfg.columns, rows, sl, barcode.ColorScheme16, optionModuleHeight), nil
}

func compact(data string, c Compaction) ([]int, error) {
	if c == CompactionByte {
		return encodeBinary([]byte(data), encBinary), nil
	}
	return highlevelEncode(data)
}
