package qrterm

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	out, err := Render("https://top9.cc")
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) < 10 {
		t.Fatalf("expected at least 10 QR rows, got %d", len(lines))
	}
	if !strings.ContainsRune(out, '█') || !strings.ContainsRune(out, ' ') {
		t.Fatalf("expected QR output to contain block and space characters")
	}
}
