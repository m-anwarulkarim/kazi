package imageproc

import (
	"image"
	"image/draw"
)

// toRGBA converts any image to premultiplied RGBA starting at (0,0).
func toRGBA(src image.Image) *image.RGBA {
	if r, ok := src.(*image.RGBA); ok && r.Bounds().Min == (image.Point{}) {
		return r
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

type span struct {
	start int
	w     []float32
}

// spans precomputes, for each output pixel, which input pixels it covers and by how much
// (area averaging: the right filter for shrinking — no aliasing, no ringing).
func spans(srcN, dstN int) []span {
	out := make([]span, dstN)
	scale := float64(srcN) / float64(dstN)
	for i := 0; i < dstN; i++ {
		lo := float64(i) * scale
		hi := lo + scale
		s := int(lo)
		e := int(hi)
		if float64(e) < hi {
			e++
		}
		if e > srcN {
			e = srcN
		}
		ws := make([]float32, 0, e-s)
		var sum float64
		for j := s; j < e; j++ {
			a, z := float64(j), float64(j+1)
			if a < lo {
				a = lo
			}
			if z > hi {
				z = hi
			}
			wt := z - a
			if wt < 0 {
				wt = 0
			}
			ws = append(ws, float32(wt))
			sum += wt
		}
		if sum > 0 {
			for k := range ws {
				ws[k] = float32(float64(ws[k]) / sum)
			}
		}
		out[i] = span{start: s, w: ws}
	}
	return out
}

// resize shrinks src to w×h with area averaging (never enlarges: equal size returns a copy as RGBA).
// Works row by row so memory stays small even for 50-megapixel photos.
func resize(src image.Image, w, h int) *image.RGBA {
	in := toRGBA(src)
	sw, sh := in.Bounds().Dx(), in.Bounds().Dy()
	if w <= 0 || h <= 0 || (w >= sw && h >= sh) {
		return in
	}
	xs := spans(sw, w)
	ys := spans(sh, h)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	rowCache := map[int][]float32{}
	hrow := func(sy int) []float32 {
		if r, ok := rowCache[sy]; ok {
			return r
		}
		r := make([]float32, w*4)
		base := sy * in.Stride
		for x, sp := range xs {
			var cr, cg, cb, ca float32
			for k, wt := range sp.w {
				p := base + (sp.start+k)*4
				cr += float32(in.Pix[p]) * wt
				cg += float32(in.Pix[p+1]) * wt
				cb += float32(in.Pix[p+2]) * wt
				ca += float32(in.Pix[p+3]) * wt
			}
			r[x*4], r[x*4+1], r[x*4+2], r[x*4+3] = cr, cg, cb, ca
		}
		rowCache[sy] = r
		return r
	}

	acc := make([]float32, w*4)
	for y, sp := range ys {
		for i := range acc {
			acc[i] = 0
		}
		for k, wt := range sp.w {
			r := hrow(sp.start + k)
			for i, v := range r {
				acc[i] += v * wt
			}
		}
		// rows strictly above the next output row's start are no longer needed
		if y+1 < len(ys) {
			for key := range rowCache {
				if key < ys[y+1].start {
					delete(rowCache, key)
				}
			}
		}
		o := y * dst.Stride
		for i, v := range acc {
			v += 0.5
			if v > 255 {
				v = 255
			} else if v < 0 {
				v = 0
			}
			dst.Pix[o+i] = uint8(v)
		}
	}
	return dst
}
