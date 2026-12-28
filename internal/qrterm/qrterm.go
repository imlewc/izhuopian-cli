package qrterm

import (
	"fmt"
	"strings"

	"rsc.io/qr"
)

// Render converts text into a compact UTF-8 half-block QR code suitable for dark or light terminals.
func Render(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("qr text cannot be empty")
	}
	code, err := qr.Encode(text, qr.L)
	if err != nil {
		return "", fmt.Errorf("encode qr: %w", err)
	}

	const quiet = 2
	size := code.Size
	total := size + quiet*2
	isBlack := func(x, y int) bool {
		if x < quiet || y < quiet || x >= size+quiet || y >= size+quiet {
			return false
		}
		return code.Black(x-quiet, y-quiet)
	}

	var b strings.Builder
	for y := 0; y < total; y += 2 {
		for x := 0; x < total; x++ {
			top := isBlack(x, y)
			bottom := false
			if y+1 < total {
				bottom = isBlack(x, y+1)
			}
			// Invert polarity so the quiet zone renders white (bright blocks) on dark terminals.
			switch {
			case !top && !bottom:
				b.WriteRune('█')
			case !top && bottom:
				b.WriteRune('▀')
			case top && !bottom:
				b.WriteRune('▄')
			default:
				b.WriteRune(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}
