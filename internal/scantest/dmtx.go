//go:build go1.26

package scantest

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// dmtx decodes with dmtxread from the dmtx-utils project.
type dmtx struct {
	path string
}

func lookupDmtx(t *testing.T, f Format) (decoder, error) {
	t.Helper()
	if f != DataMatrix {
		return nil, errUnsupported
	}

	path, err := exec.LookPath("dmtxread")
	if err != nil {
		return nil, errors.New("dmtxread: not found in $PATH")
	}
	// dmtxread prints its version to stderr.
	out, err := exec.Command(path, "-V").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("dmtxread: -V: %v", err)
	}
	var v version
	if _, err := fmt.Sscanf(string(out), "dmtxread version %d.%d.%d", &v[0], &v[1], &v[2]); err != nil {
		return nil, fmt.Errorf("dmtxread: -V: unexpected output %q: %v", strings.TrimSpace(string(out)), err)
	}
	t.Logf("dmtxread: using %s, version %v", path, v)
	if err := checkVersion("dmtxread", v, version{0, 7, 5}); err != nil {
		return nil, err
	}
	return dmtx{path: path}, nil
}

func (d dmtx) decode(t *testing.T, img string) (Result, error) {
	t.Helper()

	// dmtxread doesn't report the symbology identifier, so derive it from
	// the data codewords. ISO/IEC 16022:2006 §11.5 requires it for GS1.
	cws, err := d.run(t, "--codewords", img)
	if err != nil {
		return Result{}, err
	}
	var data []int
	for line := range strings.Lines(string(cws)) {
		// d:<value> is a data codeword.
		// p: and e: are padding and error correction.
		v, ok := strings.CutPrefix(strings.TrimSpace(line), "d:")
		if !ok {
			continue
		}
		cw, err := strconv.Atoi(v)
		if err != nil {
			return Result{}, fmt.Errorf("parsing codewords: %v\n%s", err, cws)
		}
		data = append(data, cw)
	}
	// Symbology identifiers are defined by ISO/IEC 15424, with the Data
	// Matrix options in ISO/IEC 16022 Annex N. ECC 200 is "]d1"; the
	// library doesn't encode ECC 000-140.
	id := "]d1"
	switch {
	case len(data) == 0:
		return Result{}, fmt.Errorf("no data codewords in output:\n%s", cws)
	case data[0] == 233:
		return Result{}, errors.New("structured append is unsupported")
	case data[0] == 241:
		return Result{}, errors.New("ECI is unsupported")
	case data[0] == 236 || data[0] == 237:
		return Result{}, errors.New("macro 05/06 is unsupported")
	case data[0] == 232:
		// FNC1 first: GS1 (§11.1)
		id = "]d2"
	case len(data) > 1 && data[1] == 232:
		return Result{}, errors.New("FNC1 in the second position is unsupported")
	}

	// Read the data as transmitted, where a separator FNC1 is GS (§5.2.4.6).
	out, err := d.run(t, "--gs1", "29", img)
	if err != nil {
		return Result{}, err
	}
	if id == "]d2" {
		// The first FNC1 isn't transmitted (§11.1).
		var ok bool
		if out, ok = bytes.CutPrefix(out, []byte{0x1d}); !ok {
			return Result{}, fmt.Errorf("GS1 data %q doesn't start with GS", out)
		}
	}
	return Result{Data: out, Identifier: id}, nil
}

// run runs dmtxread on img for the first symbol.
//
// It returns an error when dmtxread finds no symbol.
func (d dmtx) run(t *testing.T, args ...string) ([]byte, error) {
	t.Helper()
	// dmtxread prints nothing between symbols, so stop after the first;
	// "exactly one symbol" can't be checked.
	args = append([]string{"--stop-after", "1"}, args...)
	cmd := exec.Command(d.path, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if s := strings.TrimSpace(stderr.String()); s != "" {
		t.Logf("dmtxread: stderr: %s", s)
	}
	// dmtxread exits 1 with no output when it finds no symbol.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && len(stdout) == 0 {
		return nil, errors.New("no symbol found")
	}
	if err != nil {
		return nil, fmt.Errorf("dmtxread %s: %v", strings.Join(args, " "), err)
	}
	return stdout, nil
}
