//go:build go1.26

package scantest

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

type zxing struct {
	path string
	// filter is passed to -formats, such as "Code 39 Standard".
	filter string
	// reported is the Format the result must have, such as "Code 39".
	reported string
}

func lookupZXing(t *testing.T, f Format) (decoder, error) {
	t.Helper()
	var format, reported string
	switch f {
	case QRCode:
		format = "QR Code"
	case PDF417:
		format = "PDF417"
	case DataMatrix:
		format = "Data Matrix"
	case Aztec:
		format = "Aztec"
	case Codabar:
		format = "Codabar"
	case Code39:
		// Read strictly so "+A" isn't guessed to be full ASCII "a".
		// The result is reported differently to the specified format.
		format, reported = "Code 39 Standard", "Code 39"
	case Code39FullASCII:
		format = "Code 39 Extended"
	case Code93:
		format = "Code 93"
	case EAN8:
		format = "EAN-8"
	case EAN13:
		format = "EAN-13"
	case ITF:
		format = "ITF"
	case Code128:
		format = "Code 128"
	default:
		return nil, errUnsupported
	}
	if reported == "" {
		reported = format
	}

	path, err := exec.LookPath("ZXingReader")
	if err != nil {
		return nil, errors.New("ZXingReader: not found in $PATH")
	}
	out, err := exec.Command(path, "-version").Output()
	if err != nil {
		return nil, fmt.Errorf("ZXingReader: -version: %v", err)
	}
	var v version
	if _, err := fmt.Sscanf(string(out), "ZXingReader version %d.%d.%d", &v[0], &v[1], &v[2]); err != nil {
		return nil, fmt.Errorf("ZXingReader: -version: unexpected output %q: %v", strings.TrimSpace(string(out)), err)
	}
	t.Logf("ZXingReader: using %s, version %v", path, v)
	if err := checkVersion("ZXingReader", v, version{3, 1, 1}); err != nil {
		return nil, err
	}
	return zxing{path: path, filter: format, reported: reported}, nil
}

func (z zxing) decode(t *testing.T, img string) (Result, error) {
	t.Helper()

	// ZXingReader prints a line of JSON for each symbol it finds, with Error
	// set when the symbol fails to decode. Otherwise stdout is empty, and the
	// exit status and stderr say why.
	cmd := exec.Command(z.path, "-formats", z.filter, "-errors", "-json", img)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if s := strings.TrimSpace(stderr.String()); s != "" {
		t.Logf("ZXingReader: stderr: %s", s)
	}
	if len(stdout) == 0 && err != nil {
		return Result{}, err
	}

	var decoded, failed []zxingResult
	dec := json.NewDecoder(bytes.NewReader(stdout))
	for dec.More() {
		var res zxingResult
		if err := dec.Decode(&res); err != nil {
			return Result{}, fmt.Errorf("parsing output: %v\n%s", err, stdout)
		}
		if res.Error != "" {
			failed = append(failed, res)
		} else {
			decoded = append(decoded, res)
		}
	}
	switch {
	case len(decoded) == 0 && len(failed) == 0:
		return Result{}, errors.New("no symbol found")
	case len(decoded) == 0:
		return Result{}, errors.New(failed[0].Error)
	case len(decoded) > 1:
		return Result{}, fmt.Errorf("found %d symbols, want 1", len(decoded))
	}
	res := decoded[0]
	if res.Format != z.reported {
		return Result{}, fmt.Errorf("format = %q, want %q", res.Format, z.reported)
	}
	if res.Identifier == "" {
		return Result{}, errors.New("no symbology identifier")
	}
	return Result{Data: res.Bytes, Identifier: res.Identifier}, nil
}

// zxingResult holds the fields of ZXingReader -json output.
type zxingResult struct {
	Format string `json:"Format"`
	// Bytes is the exact decoded content.
	Bytes hexBytes `json:"Bytes"`
	// Identifier is the symbology identifier, such as "]d2".
	Identifier string `json:"Identifier"`
	Error      string `json:"Error"`
}

// hexBytes decodes space-separated hex, such as "50 44 46".
type hexBytes []byte

func (b *hexBytes) UnmarshalText(text []byte) error {
	decoded, err := hex.DecodeString(strings.ReplaceAll(string(text), " ", ""))
	if err != nil {
		return err
	}
	*b = decoded
	return nil
}
