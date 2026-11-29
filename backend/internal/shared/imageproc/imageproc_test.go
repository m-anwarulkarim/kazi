package imageproc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"

	"github.com/gen2brain/webp"
)

func halves(w, h int, left, right color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < w/2 {
				img.Set(x, y, left)
			} else {
				img.Set(x, y, right)
			}
		}
	}
	return img
}

// withOrientation inserts an EXIF APP1 segment carrying Orientation=o right after SOI.
func withOrientation(jpg []byte, o uint16) []byte {
	tiff := []byte("MM\x00\x2a\x00\x00\x00\x08")
	ifd := make([]byte, 2+12+4)
	binary.BigEndian.PutUint16(ifd[0:], 1)
	binary.BigEndian.PutUint16(ifd[2:], 0x0112)
	binary.BigEndian.PutUint16(ifd[4:], 3)
	binary.BigEndian.PutUint32(ifd[6:], 1)
	binary.BigEndian.PutUint16(ifd[10:], o)
	payload := append([]byte("Exif\x00\x00"), append(tiff, ifd...)...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	out = append(out, payload...)
	return append(out, jpg[2:]...)
}

func decodeOut(t *testing.T, r *Result) image.Image {
	t.Helper()
	if Format(r.Data) != "webp" {
		t.Fatalf("output is not webp")
	}
	img, err := webp.Decode(bytes.NewReader(r.Data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func isRed(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r > 0xB000 && g < 0x5000 && b < 0x5000
}
func isBlue(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return b > 0xB000 && r < 0x5000 && g < 0x5000
}

func TestJPEGResizedAndUprighted(t *testing.T) {
	var buf bytes.Buffer
	// a "sideways" phone photo: 4000×3000 pixels, left red / right blue, Orientation=6
	_ = jpeg.Encode(&buf, halves(4000, 3000, color.RGBA{220, 0, 0, 255}, color.RGBA{0, 0, 220, 255}), &jpeg.Options{Quality: 90})
	src := withOrientation(buf.Bytes(), 6)
	if jpegOrientation(src) != 6 {
		t.Fatal("orientation not read")
	}
	start := time.Now()
	r, err := ToWebP(src, PresetFor("menu"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("4000×3000 JPEG %d KB → %d×%d WebP %d KB in %v", len(src)/1024, r.Width, r.Height, len(r.Data)/1024, time.Since(start))
	// rotated 90° clockwise: displayed portrait 900×1200, red (was left) now on top
	if r.Width != 900 || r.Height != 1200 {
		t.Fatalf("size %d×%d", r.Width, r.Height)
	}
	img := decodeOut(t, r)
	if !isRed(img.At(450, 200)) || !isBlue(img.At(450, 1000)) {
		t.Fatalf("not upright: top %v bottom %v", img.At(450, 200), img.At(450, 1000))
	}
	if bytes.Contains(r.Data, []byte("Exif")) {
		t.Fatal("metadata leaked")
	}
}

func TestAllOrientations(t *testing.T) {
	// 2×3 image with a unique colour per pixel; check each orientation against the EXIF spec
	src := image.NewRGBA(image.Rect(0, 0, 2, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 2; x++ {
			src.Set(x, y, color.RGBA{uint8(x), uint8(y), 0, 255})
		}
	}
	at := func(img *image.RGBA, x, y int) [2]uint8 { c := img.RGBAAt(x, y); return [2]uint8{c.R, c.G} }
	// where source pixel (0,0) (top-left) must end up after correction
	want := map[int][2]int{1: {0, 0}, 2: {1, 0}, 3: {1, 2}, 4: {0, 2}, 5: {0, 0}, 6: {2, 0}, 7: {2, 1}, 8: {0, 1}}
	for o, p := range want {
		out := orient(src, o)
		if got := at(out, p[0], p[1]); got != [2]uint8{0, 0} {
			t.Errorf("orientation %d: (%d,%d) holds %v", o, p[0], p[1], got)
		}
		if o >= 5 && (out.Bounds().Dx() != 3 || out.Bounds().Dy() != 2) {
			t.Errorf("orientation %d should swap size", o)
		}
	}
}

func TestPNGKeepsTransparency(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 800, 800))
	for y := 0; y < 800; y++ {
		for x := 0; x < 800; x++ {
			if x > 200 && x < 600 && y > 200 && y < 600 {
				img.Set(x, y, color.NRGBA{0, 200, 100, 255})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	r, err := ToWebP(buf.Bytes(), PresetFor("avatars"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Width != 512 || r.Height != 512 {
		t.Fatalf("avatar size %d×%d", r.Width, r.Height)
	}
	out := decodeOut(t, r)
	if _, _, _, a := out.At(10, 10).RGBA(); a != 0 {
		t.Fatalf("corner should stay transparent, alpha=%d", a)
	}
	if _, _, _, a := out.At(256, 256).RGBA(); a < 0xF000 {
		t.Fatalf("centre should be opaque, alpha=%d", a)
	}
}

func TestSmallImageNotUpscaled(t *testing.T) {
	var buf bytes.Buffer
	_ = png.Encode(&buf, halves(300, 200, color.White, color.Black))
	r, err := ToWebP(buf.Bytes(), PresetFor("banners"))
	if err != nil || r.Width != 300 || r.Height != 200 {
		t.Fatalf("got %+v err %v", r, err)
	}
}

func TestAnimatedGIFStaysAnimated(t *testing.T) {
	pal := color.Palette{color.Transparent, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}}
	g := &gif.GIF{LoopCount: 0}
	for i := 0; i < 4; i++ {
		fr := image.NewPaletted(image.Rect(0, 0, 2400, 1200), pal)
		for y := 0; y < 1200; y++ {
			for x := 0; x < 2400; x++ {
				fr.SetColorIndex(x, y, uint8(1+i%2))
			}
		}
		g.Image = append(g.Image, fr)
		g.Delay = append(g.Delay, 20)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	// a small patch frame to exercise compositing
	patch := image.NewPaletted(image.Rect(100, 100, 200, 200), pal)
	for i := range patch.Pix {
		patch.Pix[i] = 1
	}
	g.Image = append(g.Image, patch)
	g.Delay = append(g.Delay, 0)
	g.Disposal = append(g.Disposal, gif.DisposalPrevious)
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	r, err := ToWebP(buf.Bytes(), PresetFor("ads"))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Animated || r.Width != 1920 || r.Height != 960 {
		t.Fatalf("got animated=%v %d×%d", r.Animated, r.Width, r.Height)
	}
	anim, err := webp.DecodeAll(bytes.NewReader(r.Data))
	if err != nil || len(anim.Image) != 5 {
		t.Fatalf("frames: %v %v", err, anim)
	}
	if anim.Delay[0] != 200 || anim.Delay[4] != 100 {
		t.Fatalf("delays %v", anim.Delay)
	}
	if !isBlue(anim.Image[3].At(900, 500)) {
		t.Fatalf("frame 4 should be blue: %v", anim.Image[3].At(900, 500))
	}
}

func TestWebPPassthroughAndReencode(t *testing.T) {
	var buf bytes.Buffer
	_ = webp.Encode(&buf, halves(800, 600, color.White, color.Black), webp.Options{Quality: 80})
	r, err := ToWebP(buf.Bytes(), PresetFor("menu"))
	if err != nil || !r.Passthrough || !bytes.Equal(r.Data, buf.Bytes()) {
		t.Fatalf("already-small webp should pass through untouched: %+v %v", r, err)
	}
	r, err = ToWebP(buf.Bytes(), PresetFor("avatars"))
	if err != nil || r.Passthrough || r.Width != 512 || r.Height != 384 {
		t.Fatalf("too-big webp should be shrunk: %+v %v", r, err)
	}
}

func pngHeader(w, h uint32) []byte {
	b := []byte("\x89PNG\r\n\x1a\n")
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 6
	chunk := make([]byte, 4)
	binary.BigEndian.PutUint32(chunk, 13)
	chunk = append(chunk, "IHDR"...)
	chunk = append(chunk, ihdr...)
	crc := make([]byte, 4)
	binary.BigEndian.PutUint32(crc, crc32.ChecksumIEEE(append([]byte("IHDR"), ihdr...)))
	return append(append(b, chunk...), crc...)
}

func TestRejections(t *testing.T) {
	if _, err := ToWebP(pngHeader(20000, 20000), PresetFor("menu")); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("decompression bomb not stopped: %v", err)
	}
	if _, err := ToWebP(pngHeader(9000, 9000), PresetFor("menu")); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("81 MP image should be refused: %v", err)
	}
	heic := append([]byte{0, 0, 0, 0x18}, []byte("ftypheic\x00\x00\x00\x00mif1heic")...)
	if _, err := ToWebP(heic, PresetFor("menu")); !errors.Is(err, ErrHEIC) {
		t.Fatalf("heic: %v", err)
	}
	if _, err := ToWebP([]byte("%PDF-1.7 hello"), PresetFor("menu")); !errors.Is(err, ErrNotImage) {
		t.Fatalf("pdf: %v", err)
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, halves(400, 300, color.White, color.Black), nil)
	if _, err := ToWebP(buf.Bytes()[:200], PresetFor("menu")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("truncated jpeg: %v", err)
	}
}

func TestPresets(t *testing.T) {
	if PresetFor("KYB").Quality < 90 || PresetFor("unknown-folder") != PresetFor("general") {
		t.Fatal("presets")
	}
	if w, h := fit(4000, 3000, 1200); w != 1200 || h != 900 {
		t.Fatal(w, h)
	}
	if w, h := fit(1000, 4000, 1600); w != 400 || h != 1600 {
		t.Fatal(w, h)
	}
}
