package output

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestPrinterJSONEnvelope(t *testing.T) {
	var out, errBuf bytes.Buffer
	p, err := New("json", false, &out, &errBuf)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	p.UpdateAvailable = "0.2.0"

	code := p.Success(map[string]any{"hello": "world"}, nil)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want 0", code)
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !env.OK || env.Error != nil || env.Meta.UpdateAvailable != "0.2.0" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestPrinterInsufficientBalance(t *testing.T) {
	var out, errBuf bytes.Buffer
	p, _ := New("json", false, &out, &errBuf)
	code := p.Error(ExitInsufficientBalance, "insufficient_balance", "balance too low", 402)
	if code != ExitInsufficientBalance {
		t.Fatalf("code = %d, want 4", code)
	}
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if env.OK || env.Error == nil || env.Error.RechargeURL != RechargeURL {
		t.Fatalf("unexpected error envelope: %+v", env)
	}
}

func TestPrinterTextMode(t *testing.T) {
	var out, errBuf bytes.Buffer
	p, _ := New("text", false, &out, &errBuf)
	p.UpdateAvailable = "0.3.0"
	p.Success(nil, func(w io.Writer) {
		_, _ = io.WriteString(w, "done\n")
	})
	if out.String() != "done\n" {
		t.Fatalf("stdout = %q, want done\\n", out.String())
	}
	if !strings.Contains(errBuf.String(), "0.3.0") {
		t.Fatalf("stderr missing update notice: %q", errBuf.String())
	}
}
