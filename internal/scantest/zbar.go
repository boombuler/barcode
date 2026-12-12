//go:build go1.26

package scantest

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

type zbar struct {
	path      string
	symbology string // name used by zbarimg
}

func lookupZBar(t *testing.T, f Format) (decoder, error) {
	t.Helper()
	var symbology string
	switch f {
	case QRCode:
		symbology = "qrcode"
	case Codabar:
		symbology = "codabar"
	case Code39:
		symbology = "code39"
	case Code93:
		symbology = "code93"
	case EAN8:
		symbology = "ean8"
	case EAN13:
		symbology = "ean13"
	case ITF:
		symbology = "i25"
	case Code128:
		symbology = "code128"
	default:
		return nil, errUnsupported
	}

	path, err := exec.LookPath("zbarimg")
	if err != nil {
		return nil, errors.New("zbarimg: not found in $PATH")
	}
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return nil, fmt.Errorf("zbarimg: --version: %v", err)
	}
	var v version
	if _, err := fmt.Sscanf(string(out), "%d.%d.%d", &v[0], &v[1], &v[2]); err != nil {
		return nil, fmt.Errorf("zbarimg: --version: unexpected output %q: %v", strings.TrimSpace(string(out)), err)
	}
	t.Logf("zbarimg: using %s, version %v", path, v)
	if err := checkVersion("zbarimg", v, version{0, 23, 93}); err != nil {
		return nil, err
	}
	return zbar{path: path, symbology: symbology}, nil
}

func (z zbar) decode(t *testing.T, img string) (Result, error) {
	t.Helper()

	cmd := exec.Command(z.path, "-q",
		// Print each symbol's data followed by a newline.
		"--raw",
		// Limit symbology to the type under test.
		"-Sdisable", "-S"+z.symbology+".enable",
		// Prevents converting data to UTF-8 so it doesn't
		// guess other encodings (e.g. Shift JIS) when the
		// data isn't UTF-8.
		"-S"+z.symbology+".binary",
		img)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if s := strings.TrimSpace(stderr.String()); s != "" {
		t.Logf("zbarimg: stderr: %s", s)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 4 {
		return Result{}, errors.New("no symbol found")
	}
	if err != nil {
		return Result{}, err
	}
	data, ok := bytes.CutSuffix(stdout, []byte("\n"))
	if !ok {
		return Result{}, fmt.Errorf("output %q doesn't end in a newline", stdout)
	}
	// zbarimg reports no symbology identifier.
	return Result{Data: data}, nil
}
