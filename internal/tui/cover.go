package tui

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

// SupportsSixel detects terminals known to support native Sixel pixel graphics.
func SupportsSixel() bool {
	if os.Getenv("WT_SESSION") != "" || os.Getenv("WT_PROFILE_ID") != "" {
		return true // Windows Terminal 1.22+ natively supports Sixel
	}
	if os.Getenv("KONSOLE_VERSION") != "" {
		return true // KDE Konsole (e.g. CachyOS / Arch KDE) supports Sixel
	}
	termProg := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	switch termProg {
	case "wezterm", "iterm.app", "mintty", "rio", "vscode":
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if strings.Contains(term, "sixel") || strings.Contains(term, "foot") || strings.Contains(term, "mlterm") {
		return true
	}
	return false
}

// RenderCoverSixel encodes JPEG/PNG bytes into a crisp Sixel graphics escape sequence
// using a 6x6x6 (216-color) palette with Floyd-Steinberg dithering and RLE compression.
// Returns the Sixel escape sequence and the rendered pixel dimensions (width, height).
func RenderCoverSixel(imgBytes []byte, maxPxW, maxPxH int) (string, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return "", 0, 0, err
	}
	b := img.Bounds()
	srcW := b.Dx()
	srcH := b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return "", 0, 0, fmt.Errorf("empty image")
	}

	// Preserve aspect ratio within maxPxW x maxPxH
	targetW := maxPxW
	targetH := int(float64(targetW) * float64(srcH) / float64(srcW))
	if targetH > maxPxH {
		targetH = maxPxH
		targetW = int(float64(targetH) * float64(srcW) / float64(srcH))
	}
	if targetW < 12 {
		targetW = 12
	}
	if targetH < 12 {
		targetH = 12
	}

	// Downsample with box filter into float RGB buffer for dithering
	rBuf := make([]float64, targetW*targetH)
	gBuf := make([]float64, targetW*targetH)
	bBuf := make([]float64, targetW*targetH)

	for py := 0; py < targetH; py++ {
		y0 := b.Min.Y + py*srcH/targetH
		y1 := b.Min.Y + (py+1)*srcH/targetH
		if y1 <= y0 {
			y1 = y0 + 1
		}
		if y1 > b.Max.Y {
			y1 = b.Max.Y
		}
		for px := 0; px < targetW; px++ {
			x0 := b.Min.X + px*srcW/targetW
			x1 := b.Min.X + (px+1)*srcW/targetW
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if x1 > b.Max.X {
				x1 = b.Max.X
			}
			var rSum, gSum, bSum, cnt uint64
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					r, g, bl, _ := img.At(x, y).RGBA()
					rSum += uint64(r >> 8)
					gSum += uint64(g >> 8)
					bSum += uint64(bl >> 8)
					cnt++
				}
			}
			idx := py*targetW + px
			if cnt > 0 {
				rBuf[idx] = float64(rSum) / float64(cnt)
				gBuf[idx] = float64(gSum) / float64(cnt)
				bBuf[idx] = float64(bSum) / float64(cnt)
			}
		}
	}

	// Quantize to 6x6x6 palette (indices 0..215) with Floyd-Steinberg dithering
	quant := func(v float64) (int, float64) {
		if v < 0 {
			v = 0
		} else if v > 255 {
			v = 255
		}
		level := int((v/255.0)*5.0 + 0.5)
		if level < 0 {
			level = 0
		} else if level > 5 {
			level = 5
		}
		return level, float64(level) * 51.0
	}

	palIdx := make([]uint8, targetW*targetH)
	used := [216]bool{}

	for y := 0; y < targetH; y++ {
		for x := 0; x < targetW; x++ {
			i := y*targetW + x
			oldR, oldG, oldB := rBuf[i], gBuf[i], bBuf[i]
			rq, nr := quant(oldR)
			gq, ng := quant(oldG)
			bq, nb := quant(oldB)

			c := uint8(rq*36 + gq*6 + bq)
			palIdx[i] = c
			used[c] = true

			er, eg, eb := oldR-nr, oldG-ng, oldB-nb
			spread := func(nx, ny int, w float64) {
				if nx >= 0 && nx < targetW && ny >= 0 && ny < targetH {
					ni := ny*targetW + nx
					rBuf[ni] += er * w
					gBuf[ni] += eg * w
					bBuf[ni] += eb * w
				}
			}
			spread(x+1, y, 7.0/16.0)
			spread(x-1, y+1, 3.0/16.0)
			spread(x, y+1, 5.0/16.0)
			spread(x+1, y+1, 1.0/16.0)
		}
	}

	var sb strings.Builder
	sb.Grow(targetW * targetH)
	// DCS P1;P2;P3 q -> P2=1 (transparent bg)
	sb.WriteString("\x1bP0;1;0q")
	fmt.Fprintf(&sb, "\"1;1;%d;%d", targetW, targetH)

	// Emit only palette colors actually used
	for c := 0; c < 216; c++ {
		if !used[c] {
			continue
		}
		rq := c / 36
		gq := (c / 6) % 6
		bq := c % 6
		fmt.Fprintf(&sb, "#%d;2;%d;%d;%d", c, rq*20, gq*20, bq*20)
	}

	// Emit sixel bands (6 pixel rows per band)
	rowBits := make([]byte, targetW)
	for bandY := 0; bandY < targetH; bandY += 6 {
		bandH := 6
		if bandY+bandH > targetH {
			bandH = targetH - bandY
		}
		// Find colors present in this band
		var bandUsed [216]bool
		for dy := 0; dy < bandH; dy++ {
			off := (bandY + dy) * targetW
			for x := 0; x < targetW; x++ {
				bandUsed[palIdx[off+x]] = true
			}
		}
		firstColor := true
		for c := 0; c < 216; c++ {
			if !bandUsed[c] {
				continue
			}
			if !firstColor {
				sb.WriteByte('$') // carriage return to start of band
			}
			firstColor = false
			fmt.Fprintf(&sb, "#%d", c)

			lastNonZero := -1
			for x := 0; x < targetW; x++ {
				var bits byte
				for dy := 0; dy < bandH; dy++ {
					if palIdx[(bandY+dy)*targetW+x] == uint8(c) {
						bits |= 1 << uint(dy)
					}
				}
				rowBits[x] = bits
				if bits != 0 {
					lastNonZero = x
				}
			}
			if lastNonZero < 0 {
				continue
			}

			// RLE encode rowBits[0..lastNonZero]
			x := 0
			for x <= lastNonZero {
				v := rowBits[x]
				run := 1
				for x+run <= lastNonZero && rowBits[x+run] == v {
					run++
				}
				ch := byte(v + 63)
				if run >= 4 {
					fmt.Fprintf(&sb, "!%d%c", run, ch)
				} else {
					for k := 0; k < run; k++ {
						sb.WriteByte(ch)
					}
				}
				x += run
			}
		}
		if bandY+6 < targetH {
			sb.WriteByte('-') // next 6-row band
		}
	}

	// String Terminator
	sb.WriteString("\x1b\\")
	return sb.String(), targetW, targetH, nil
}
