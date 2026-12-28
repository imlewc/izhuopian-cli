package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/imlewc/izhuopian-cli/internal/version"
)

const (
	ExitOK                  = 0
	ExitError               = 1
	ExitUsage               = 2
	ExitAuthFailed          = 3
	ExitInsufficientBalance = 4
)

const RechargeURL = "https://top9.cc/recharge"

// Mode represents output formatting mode.
type Mode string

const (
	ModeAuto Mode = "auto"
	ModeJSON Mode = "json"
	ModeText Mode = "text"
)

// Envelope is the canonical JSON output structure for machine/agent callers.
type Envelope struct {
	OK    bool       `json:"ok"`
	Data  any        `json:"data"`
	Error *ErrorBody `json:"error"`
	Meta  Meta       `json:"meta"`
}

// ErrorBody describes a structured CLI error.
type ErrorBody struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	HTTPStatus  int    `json:"http_status,omitempty"`
	RechargeURL string `json:"recharge_url,omitempty"`
}

// Meta carries version and update metadata.
type Meta struct {
	Version         string `json:"version"`
	UpdateAvailable string `json:"update_available,omitempty"`
}

// Printer emits structured JSON or human-friendly text output.
type Printer struct {
	Mode            Mode
	Stdout          io.Writer
	Stderr          io.Writer
	UpdateAvailable string
}

// New creates a Printer with resolved mode.
func New(rawMode string, jsonFlag bool, stdout, stderr io.Writer) (*Printer, error) {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	m := Mode(strings.ToLower(strings.TrimSpace(rawMode)))
	if jsonFlag {
		m = ModeJSON
	}
	if m == "" {
		m = ModeAuto
	}
	switch m {
	case ModeAuto:
		if f, ok := stdout.(*os.File); ok && isTTY(f) {
			m = ModeText
		} else {
			m = ModeJSON
		}
	case ModeJSON, ModeText:
	default:
		return nil, fmt.Errorf("invalid --output value %q: expected auto, json, or text", rawMode)
	}
	return &Printer{
		Mode:   m,
		Stdout: stdout,
		Stderr: stderr,
	}, nil
}

func isTTY(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

// IsJSON returns true when structured JSON output is active.
func (p *Printer) IsJSON() bool {
	return p.Mode == ModeJSON
}

// Success writes a successful result (JSON envelope or textFn output).
func (p *Printer) Success(data any, textFn func(io.Writer)) int {
	if p.IsJSON() {
		p.writeJSON(Envelope{
			OK:   true,
			Data: data,
			Meta: Meta{
				Version:         version.Version,
				UpdateAvailable: p.UpdateAvailable,
			},
		})
		return ExitOK
	}
	if textFn != nil {
		textFn(p.Stdout)
	}
	if p.UpdateAvailable != "" {
		_, _ = fmt.Fprintf(p.Stderr, "\nUpdate available: %s -> %s (run `izhuopian self update`)\n", version.Version, p.UpdateAvailable)
	}
	return ExitOK
}

// Error writes an error result and returns the matching exit code.
func (p *Printer) Error(exitCode int, code, message string, httpStatus int) int {
	body := &ErrorBody{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
	}
	if exitCode == ExitInsufficientBalance {
		body.RechargeURL = RechargeURL
	}
	if p.IsJSON() {
		p.writeJSON(Envelope{
			OK:    false,
			Data:  nil,
			Error: body,
			Meta: Meta{
				Version:         version.Version,
				UpdateAvailable: p.UpdateAvailable,
			},
		})
		return exitCode
	}
	_, _ = fmt.Fprintf(p.Stderr, "Error [%s]: %s\n", code, message)
	if body.RechargeURL != "" {
		_, _ = fmt.Fprintf(p.Stderr, "Recharge: %s\n", body.RechargeURL)
	}
	return exitCode
}

func (p *Printer) writeJSON(env Envelope) {
	enc := json.NewEncoder(p.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(env)
}
