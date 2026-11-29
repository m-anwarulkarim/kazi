package imageproc

import (
	"encoding/binary"
	"image"
	"image/draw"
	"image/gif"
)

// composeGIF turns GIF frames (often small patches with disposal rules) into
// full-size frames, and GIF delays (1/100 s) into milliseconds.
func composeGIF(g *gif.GIF) ([]image.Image, []int) {
	w, h := g.Config.Width, g.Config.Height
	if w == 0 || h == 0 {
		b := g.Image[0].Bounds()
		w, h = b.Max.X, b.Max.Y
	}
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	frames := make([]image.Image, 0, len(g.Image))
	delays := make([]int, 0, len(g.Image))
	for i, fr := range g.Image {
		var restore *image.RGBA
		disposal := byte(0)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if disposal == gif.DisposalPrevious {
			restore = image.NewRGBA(canvas.Bounds())
			copy(restore.Pix, canvas.Pix)
		}
		draw.Draw(canvas, fr.Bounds(), fr, fr.Bounds().Min, draw.Over)

		snap := image.NewRGBA(canvas.Bounds())
		copy(snap.Pix, canvas.Pix)
		frames = append(frames, snap)
		d := 0
		if i < len(g.Delay) {
			d = g.Delay[i] * 10
		}
		delays = append(delays, d)

		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, fr.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = restore
		}
	}
	return frames, delays
}

type webpInfo struct {
	animated bool
	metadata bool // EXIF or XMP chunk present
}

// scanWebP walks the RIFF chunks of a WebP file.
func scanWebP(data []byte) webpInfo {
	var info webpInfo
	for p := 12; p+8 <= len(data); {
		id := string(data[p : p+4])
		size := int(binary.LittleEndian.Uint32(data[p+4 : p+8]))
		switch id {
		case "ANIM", "ANMF":
			info.animated = true
		case "EXIF", "XMP ":
			info.metadata = true
		}
		next := p + 8 + size + size%2
		if next <= p || next > len(data) {
			break
		}
		p = next
	}
	return info
}
