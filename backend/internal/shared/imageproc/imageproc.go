// Package imageproc turns every uploaded picture into a web-ready WebP:
// it checks the file really is an image of sane size, straightens phone photos
// (EXIF orientation), shrinks it to the size its use needs, drops all metadata
// (GPS, camera, etc.) and encodes WebP — animated GIF/WebP stay animated.
package imageproc

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"runtime"
	"strings"

	"github.com/gen2brain/webp"
)

// Preset is how big and how good an image of one kind should be.
type Preset struct {
	MaxDim       int  // longest side in pixels; never upscaled unless SmartProduct is true
	Quality      int  // WebP quality 1–100
	SmartProduct bool // trim borders, upscale tiny thumbnails, and frame extreme aspect ratios
}

var presets = map[string]Preset{
	"avatars":       {MaxDim: 512, Quality: 80},
	"menu":          {MaxDim: 1200, Quality: 82, SmartProduct: true},
	"products":      {MaxDim: 1200, Quality: 82, SmartProduct: true},
	"reviews":       {MaxDim: 1200, Quality: 80},
	"restaurants":   {MaxDim: 1920, Quality: 82},
	"banners":       {MaxDim: 1920, Quality: 82},
	"verticals":     {MaxDim: 1920, Quality: 82},
	"ads":           {MaxDim: 1920, Quality: 82},
	"gallery":       {MaxDim: 1920, Quality: 82},
	"categories":    {MaxDim: 800, Quality: 82}, // shown as small circles and card covers
	"brands":        {MaxDim: 512, Quality: 85}, // brand logos shown in pickers and catalog cards
	"filters":       {MaxDim: 512, Quality: 88}, // crisp storefront filter badge/sign icons (Halal, Vegan, etc.)
	"deliveries":    {MaxDim: 1600, Quality: 80},
	"support":       {MaxDim: 1600, Quality: 80},
	"general":       {MaxDim: 1600, Quality: 80},
	"kyb":           {MaxDim: 2500, Quality: 92}, // documents: text must stay readable
	"onboarding":    {MaxDim: 2500, Quality: 92},
	"prescriptions": {MaxDim: 2500, Quality: 92},
}

// PresetFor returns the preset for an upload folder (general for unknown ones).
func PresetFor(folder string) Preset {
	if p, ok := presets[strings.ToLower(strings.TrimSpace(folder))]; ok {
		return p
	}
	return presets["general"]
}

// Safety limits: refuse images that would need huge amounts of memory to decode.
const (
	MaxSide        = 16384       // pixels per side
	MaxPixels      = 50_000_000  // pixels in one frame (≈ 200 MB decoded)
	MaxFrames      = 500         // animation frames
	MaxAnimPixels  = 150_000_000 // frames × width × height before resizing
	ContentTypeOut = "image/webp"
	ExtOut         = ".webp"
)

var (
	// ErrNotImage means the bytes are not a JPEG, PNG, GIF or WebP.
	ErrNotImage = errors.New("imageproc: not a supported image (use JPG, PNG, GIF or WebP)")
	// ErrHEIC is returned for iPhone HEIC/HEIF photos.
	ErrHEIC = errors.New("imageproc: HEIC/HEIF photos are not supported — please upload JPG or PNG")
	// ErrTooLarge means the image's dimensions exceed the safety limits.
	ErrTooLarge = errors.New("imageproc: image dimensions are too large")
	// ErrCorrupt means the file looks like an image but cannot be decoded.
	ErrCorrupt = errors.New("imageproc: the image file is damaged or incomplete")
)

// Result is the converted image.
type Result struct {
	Data         []byte
	Width        int
	Height       int
	Animated     bool
	SourceFormat string // jpeg | png | gif | webp
	Passthrough  bool   // already an optimal WebP; bytes unchanged
}

// ContentType of the output (always image/webp).
func (Result) ContentType() string { return ContentTypeOut }

// Format sniffs the container format from magic bytes.
func Format(data []byte) string {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "jpeg"
	case len(data) >= 8 && bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	case len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		return "gif"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "webp"
	case len(data) >= 12 && string(data[4:8]) == "ftyp":
		switch string(data[8:12]) {
		case "heic", "heix", "hevc", "hevx", "heim", "heis", "mif1", "msf1", "avif":
			return "heic"
		}
	}
	return ""
}

// limit CPU-heavy encodes to the number of cores so a burst of uploads can't starve the API.
var sem = make(chan struct{}, max(1, runtime.NumCPU()))

func checkSize(w, h int) error {
	if w <= 0 || h <= 0 {
		return ErrCorrupt
	}
	if w > MaxSide || h > MaxSide || w*h > MaxPixels {
		return fmt.Errorf("%w (%d×%d)", ErrTooLarge, w, h)
	}
	return nil
}

// fit returns the size that fits inside maxDim on the longest side (never upscales).
func fit(w, h, maxDim int) (int, int) {
	if maxDim <= 0 || (w <= maxDim && h <= maxDim) {
		return w, h
	}
	if w >= h {
		nh := int(float64(h)*float64(maxDim)/float64(w) + 0.5)
		return maxDim, max(1, nh)
	}
	nw := int(float64(w)*float64(maxDim)/float64(h) + 0.5)
	return max(1, nw), maxDim
}

// ToWebP converts an uploaded image to WebP according to p.
func ToWebP(data []byte, p Preset) (*Result, error) {
	if p.Quality <= 0 || p.Quality > 100 {
		p.Quality = 80
	}
	format := Format(data)
	switch format {
	case "":
		return nil, ErrNotImage
	case "heic":
		return nil, ErrHEIC
	}

	sem <- struct{}{}
	defer func() { <-sem }()

	switch format {
	case "jpeg":
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, ErrCorrupt
		}
		if err := checkSize(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrCorrupt
		}
		return encodeStill(img, jpegOrientation(data), p, format)

	case "png":
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, ErrCorrupt
		}
		if err := checkSize(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrCorrupt
		}
		return encodeStill(img, 1, p, format)

	case "gif":
		cfg, err := gif.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, ErrCorrupt
		}
		if err := checkSize(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil || len(g.Image) == 0 {
			return nil, ErrCorrupt
		}
		if len(g.Image) == 1 {
			return encodeStill(g.Image[0], 1, p, format)
		}
		if len(g.Image) > MaxFrames || len(g.Image)*cfg.Width*cfg.Height > MaxAnimPixels {
			return nil, fmt.Errorf("%w (%d frames)", ErrTooLarge, len(g.Image))
		}
		frames, delays := composeGIF(g)
		loop := g.LoopCount
		if loop < 0 {
			loop = 1 // GIF "-1" = play once
		}
		return encodeAnim(frames, delays, loop, p, format)

	default: // webp
		cfg, err := webp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, ErrCorrupt
		}
		if err := checkSize(cfg.Width, cfg.Height); err != nil {
			return nil, err
		}
		info := scanWebP(data)
		if info.animated {
			anim, err := webp.DecodeAll(bytes.NewReader(data))
			if err != nil || len(anim.Image) == 0 {
				return nil, ErrCorrupt
			}
			if len(anim.Image) > MaxFrames || len(anim.Image)*cfg.Width*cfg.Height > MaxAnimPixels {
				return nil, fmt.Errorf("%w (%d frames)", ErrTooLarge, len(anim.Image))
			}
			tw, th := fit(cfg.Width, cfg.Height, p.MaxDim)
			if tw == cfg.Width && th == cfg.Height && !info.metadata {
				return &Result{Data: data, Width: cfg.Width, Height: cfg.Height, Animated: true, SourceFormat: format, Passthrough: true}, nil
			}
			return encodeAnim(anim.Image, anim.Delay, anim.LoopCount, p, format)
		}
		tw, th := fit(cfg.Width, cfg.Height, p.MaxDim)
		needsSmartFix := false
		if p.SmartProduct && cfg.Height > 0 {
			aspect := float64(cfg.Width) / float64(cfg.Height)
			needsSmartFix = (cfg.Width < 480 && cfg.Height < 480) || aspect > 1.85 || aspect < 0.54
		}
		// Already the right size with nothing to strip: keep it, re-encoding would only lose quality.
		if !needsSmartFix && tw == cfg.Width && th == cfg.Height && !info.metadata {
			return &Result{Data: data, Width: cfg.Width, Height: cfg.Height, SourceFormat: format, Passthrough: true}, nil
		}
		img, err := webp.Decode(bytes.NewReader(data), webp.Options{AutoRotate: true})
		if err != nil {
			return nil, ErrCorrupt
		}
		return encodeStill(img, 1, p, format)
	}
}

func encodeStill(img image.Image, orientation int, p Preset, format string) (*Result, error) {
	b := img.Bounds()
	ow, oh := b.Dx(), b.Dy()
	if orientation >= 5 && orientation <= 8 {
		ow, oh = oh, ow // final (displayed) size swaps for 90° turns
	}
	tw, th := fit(ow, oh, p.MaxDim)
	rw, rh := tw, th
	if orientation >= 5 && orientation <= 8 {
		rw, rh = th, tw
	}
	var out image.Image = orient(resize(img, rw, rh), orientation)
	if p.SmartProduct {
		out = enhanceProductImage(out, p.MaxDim)
	}
	var buf bytes.Buffer
	if err := webp.Encode(&buf, out, webp.Options{Quality: p.Quality, Method: 4}); err != nil {
		return nil, fmt.Errorf("imageproc: webp encode: %w", err)
	}
	ob := out.Bounds()
	return &Result{Data: buf.Bytes(), Width: ob.Dx(), Height: ob.Dy(), SourceFormat: format}, nil
}

func encodeAnim(frames []image.Image, delays []int, loop int, p Preset, format string) (*Result, error) {
	b := frames[0].Bounds()
	tw, th := fit(b.Dx(), b.Dy(), p.MaxDim)
	out := &webp.WEBP{Image: make([]image.Image, len(frames)), Delay: make([]int, len(frames)), LoopCount: loop}
	for i, f := range frames {
		out.Image[i] = resize(f, tw, th)
		d := 100
		if i < len(delays) && delays[i] > 10 {
			d = delays[i]
		}
		out.Delay[i] = d
	}
	var buf bytes.Buffer
	if err := webp.EncodeAll(&buf, out, webp.Options{Quality: p.Quality, Method: 4}); err != nil {
		return nil, fmt.Errorf("imageproc: animated webp encode: %w", err)
	}
	return &Result{Data: buf.Bytes(), Width: tw, Height: th, Animated: true, SourceFormat: format}, nil
}
