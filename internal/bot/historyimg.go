package bot

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"tg_wallet_bot/internal/store"
)

var (
	histColorGreen = color.RGBA{R: 22, G: 163, B: 74, A: 255}
	histColorRed   = color.RGBA{R: 220, G: 38, B: 38, A: 255}
	histColorHead  = color.RGBA{R: 241, G: 245, B: 249, A: 255}
	histColorGrid  = color.RGBA{R: 226, G: 232, B: 240, A: 255}
	histColorText  = color.RGBA{R: 15, G: 23, B: 42, A: 255}
)

func renderHistoryPNG(txs []store.Transaction, title, subtitle string) ([]byte, error) {
	const (
		padX     = 12
		padY     = 12
		rowH     = 22
		titleH   = 44
		timeW    = 19 * 7
		amountW  = 11 * 7
		reasonW  = 36 * 7
		tableW   = timeW + amountW + reasonW
		imgW     = padX*2 + tableW
	)

	face := basicfont.Face7x13
	rowCount := len(txs)
	if rowCount == 0 {
		rowCount = 1
	}
	imgH := padY*2 + titleH + rowH + rowCount*rowH + 2

	img := image.NewRGBA(image.Rect(0, 0, imgW, imgH))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(histColorText),
		Face: face,
	}

	drawHistoryTitle(d, padX, padY, title, subtitle)

	y := padY + titleH
	drawRect(img, padX, y, tableW, rowH, histColorHead)
	drawHLine(img, padX, y+rowH, tableW, histColorGrid)
	drawText(d, padX+4, y+16, "Time")
	drawText(d, padX+timeW+4, y+16, "Amount")
	drawText(d, padX+timeW+amountW+4, y+16, "Reason")
	y += rowH

	if len(txs) == 0 {
		drawText(d, padX+4, y+16, "(no records)")
	} else {
		for i, t := range txs {
			if i > 0 {
				drawHLine(img, padX, y, tableW, histColorGrid)
			}
			timeStr := formatLocalTime(t.CreatedAt)
			amtStr := formatHistoryAmount(t.Amount)
			reason := truncateASCII(t.Reason, 36)

			drawText(d, padX+4, y+16, timeStr)
			amtColor := histColorGreen
			if t.Amount < 0 {
				amtColor = histColorRed
			}
			drawColoredText(img, face, padX+timeW+4, y+16, amtStr, amtColor)
			drawText(d, padX+timeW+amountW+4, y+16, reason)
			y += rowH
		}
	}

	drawVLines(img, padX, padY+titleH, tableW, rowH*(1+rowCount), []int{0, timeW, timeW + amountW, tableW}, histColorGrid)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func formatHistoryAmount(cents int64) string {
	sign := "+"
	if cents < 0 {
		sign = ""
	}
	return sign + formatMoney(cents)
}

func drawHistoryTitle(d *font.Drawer, x, y int, title, subtitle string) {
	d.Src = image.NewUniform(histColorText)
	d.Dot = fixed.P(x, y+14)
	d.DrawString(title)
	if subtitle != "" {
		d.Dot = fixed.P(x, y+32)
		d.DrawString(subtitle)
	}
}

func drawText(d *font.Drawer, x, y int, s string) {
	d.Src = image.NewUniform(histColorText)
	d.Dot = fixed.P(x, y)
	d.DrawString(s)
}

func drawColoredText(img *image.RGBA, face font.Face, x, y int, s string, c color.Color) {
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(s)
}

func drawRect(img *image.RGBA, x, y, w, h int, c color.Color) {
	draw.Draw(img, image.Rect(x, y, x+w, y+h), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func drawHLine(img *image.RGBA, x, y, w int, c color.Color) {
	draw.Draw(img, image.Rect(x, y, x+w, y+1), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func drawVLines(img *image.RGBA, x, y, w, h int, xs []int, c color.Color) {
	for _, off := range xs {
		xx := x + off
		if off == xs[len(xs)-1] {
			xx = x + w - 1
		}
		draw.Draw(img, image.Rect(xx, y, xx+1, y+h), &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
}

func truncateASCII(s string, maxChars int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if len(s) <= maxChars {
		return s
	}
	if maxChars <= 3 {
		return "..."
	}
	return s[:maxChars-3] + "..."
}

func historyCaption(u *store.User, limit int) (title, subtitle, caption string) {
	name := u.DisplayName
	if name == "" {
		name = fmt.Sprintf("%d", u.TGID)
	}
	title = fmt.Sprintf("%s (%d)", name, u.TGID)
	subtitle = fmt.Sprintf("Balance: %s  |  last %d", formatMoney(u.Balance), limit)
	caption = title + "\n" + subtitle
	return title, subtitle, caption
}