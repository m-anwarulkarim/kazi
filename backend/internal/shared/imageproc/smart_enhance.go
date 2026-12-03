package imageproc

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// enhanceProductImage cleans up bad/awkward product photos:
// 1. Trims uniform white/black/transparent screenshot borders.
// 2. Upscales tiny low-res photos (<480px) to 600px and applies gentle sharpening.
// 3. Frames extreme aspect ratios (>1.85 or <0.54) onto a 1:1 ambient blurred canvas.
func enhanceProductImage(img image.Image, maxDim int) image.Image {
	img = trimUniformBorders(img)

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return img
	}

	// Upscale tiny/blurry product thumbnails and sharpen gently.
	longSide := max(w, h)
	if longSide < 480 {
		scale := 600.0 / float64(longSide)
		nw := max(1, int(float64(w)*scale+0.5))
		nh := max(1, int(float64(h)*scale+0.5))
		img = sharpenNRGBA(toNRGBA(resize(img, nw, nh)), 0.35)
		b = img.Bounds()
		w, h = b.Dx(), b.Dy()
	}

	// Shrink to preset MaxDim if larger.
	if maxDim > 0 && (w > maxDim || h > maxDim) {
		tw, th := fit(w, h, maxDim)
		img = resize(img, tw, th)
		b = img.Bounds()
		w, h = b.Dx(), b.Dy()
	}

	// If aspect ratio is extreme (tall screenshot or ultra-wide strip), frame on 1:1 blurred backdrop.
	aspect := float64(w) / float64(h)
	if aspect > 1.85 || aspect < 0.54 {
		side := max(w, h)
		if maxDim > 0 && side > maxDim {
			side = maxDim
		}
		img = frameOnAmbientSquare(img, side)
	}

	return img
}

func toNRGBA(src image.Image) *image.NRGBA {
	if n, ok := src.(*image.NRGBA); ok && n.Bounds().Min == (image.Point{}) {
		return n
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func colorClose(a, b color.NRGBA, tol int) bool {
	if a.A < 20 && b.A < 20 {
		return true
	}
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	da := int(a.A) - int(b.A)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	if da < 0 {
		da = -da
	}
	return dr <= tol && dg <= tol && db <= tol && da <= tol
}

// trimUniformBorders removes solid/near-solid outer padding (up to 28% per side).
func trimUniformBorders(src image.Image) image.Image {
	n := toNRGBA(src)
	w, h := n.Bounds().Dx(), n.Bounds().Dy()
	if w < 40 || h < 40 {
		return src
	}

	cTL := n.NRGBAAt(0, 0)
	cBR := n.NRGBAAt(w-1, h-1)
	if !colorClose(cTL, cBR, 22) {
		return src
	}

	const tol = 22
	maxTrimX := int(float64(w) * 0.28)
	maxTrimY := int(float64(h) * 0.28)

	rowUniform := func(y int) bool {
		for x := 0; x < w; x += 2 {
			if !colorClose(n.NRGBAAt(x, y), cTL, tol) {
				return false
			}
		}
		return true
	}
	colUniform := func(x, top, bottom int) bool {
		for y := top; y < bottom; y += 2 {
			if !colorClose(n.NRGBAAt(x, y), cTL, tol) {
				return false
			}
		}
		return true
	}

	top := 0
	for top < maxTrimY && rowUniform(top) {
		top++
	}
	bottom := h
	for bottom > h-maxTrimY && bottom-1 > top+20 && rowUniform(bottom-1) {
		bottom--
	}
	left := 0
	for left < maxTrimX && colUniform(left, top, bottom) {
		left++
	}
	right := w
	for right > w-maxTrimX && right-1 > left+20 && colUniform(right-1, top, bottom) {
		right--
	}

	if top == 0 && left == 0 && right == w && bottom == h {
		return src
	}
	if right-left < 24 || bottom-top < 24 {
		return src
	}

	cropped := image.NewNRGBA(image.Rect(0, 0, right-left, bottom-top))
	draw.Draw(cropped, cropped.Bounds(), n, image.Pt(left, top), draw.Src)
	return cropped
}

// sharpenNRGBA applies a subtle 3x3 unsharp mask to improve crispness of upscaled images.
func sharpenNRGBA(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w < 3 || h < 3 || amount <= 0 {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)

	clamp := func(v float64) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(math.Round(v))
	}

	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			c := src.NRGBAAt(x, y)
			n1 := src.NRGBAAt(x-1, y)
			n2 := src.NRGBAAt(x+1, y)
			n3 := src.NRGBAAt(x, y-1)
			n4 := src.NRGBAAt(x, y+1)

			blurR := (float64(n1.R) + float64(n2.R) + float64(n3.R) + float64(n4.R)) / 4.0
			blurG := (float64(n1.G) + float64(n2.G) + float64(n3.G) + float64(n4.G)) / 4.0
			blurB := (float64(n1.B) + float64(n2.B) + float64(n3.B) + float64(n4.B)) / 4.0

			r := clamp(float64(c.R) + amount*(float64(c.R)-blurR))
			g := clamp(float64(c.G) + amount*(float64(c.G)-blurG))
			b := clamp(float64(c.B) + amount*(float64(c.B)-blurB))
			dst.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: c.A})
		}
	}
	return dst
}

// frameOnAmbientSquare builds a 1:1 square canvas with a soft blurred version of the image as backdrop.
func frameOnAmbientSquare(src image.Image, side int) image.Image {
	// Downscale tiny copy for fast smooth blur, then upscale back to square canvas.
	tiny := toNRGBA(resize(src, 24, 24))
	// Slightly darken backdrop so foreground product pops.
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			p := tiny.NRGBAAt(x, y)
			tiny.SetNRGBA(x, y, color.NRGBA{
				R: uint8(float64(p.R) * 0.65),
				G: uint8(float64(p.G) * 0.65),
				B: uint8(float64(p.B) * 0.65),
				A: 255,
			})
		}
	}
	canvas := toNRGBA(resize(tiny, side, side))

	// Fit foreground cleanly inside 92% of square side.
	fgMax := int(float64(side) * 0.92)
	fb := src.Bounds()
	fw, fh := fit(fb.Dx(), fb.Dy(), fgMax)
	fg := resize(src, fw, fh)

	ox := (side - fw) / 2
	oy := (side - fh) / 2
	draw.Draw(canvas, image.Rect(ox, oy, ox+fw, oy+fh), fg, fg.Bounds().Min, draw.Over)
	return canvas
}
