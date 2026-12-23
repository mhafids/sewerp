package usecases

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"golang.org/x/image/webp"
)

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 60, B: 60, A: 200})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestProcessLogoConvertsPNGToWebP(t *testing.T) {
	raw := makePNG(t, 200, 100)
	out, err := ProcessLogo(raw, "logo-perusahaan.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.MimeType != "image/webp" {
		t.Fatalf("expected image/webp, got %s", out.MimeType)
	}
	if out.FileName != "logo-perusahaan.webp" {
		t.Fatalf("unexpected file name %q", out.FileName)
	}
	if out.Width == nil || *out.Width != 200 || out.Height == nil || *out.Height != 100 {
		t.Fatalf("unexpected dimensions: %v x %v", out.Width, out.Height)
	}
	img, err := webp.Decode(bytes.NewReader(out.Data))
	if err != nil {
		t.Fatalf("result is not a valid webp: %v", err)
	}
	if img.Bounds().Dx() != 200 || img.Bounds().Dy() != 100 {
		t.Fatalf("decoded dimensions mismatch: %v", img.Bounds())
	}
}

func TestProcessLogoDownscalesLargeRaster(t *testing.T) {
	raw := makePNG(t, 2000, 1000)
	out, err := ProcessLogo(raw, "wide.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Width == nil || *out.Width != MaxLogoDimension || out.Height == nil || *out.Height != 800 {
		t.Fatalf("expected 1600x800, got %v x %v", out.Width, out.Height)
	}
}

func TestProcessLogoRejectsOversizedAndInvalidFiles(t *testing.T) {
	if _, err := ProcessLogo(make([]byte, MaxLogoUploadBytes+1), "big.png"); err == nil {
		t.Fatal("expected error for file over 2 MB")
	}
	if _, err := ProcessLogo([]byte("bukan gambar"), "fake.png"); err == nil {
		t.Fatal("expected error for non-image data")
	}
	if _, err := ProcessLogo(nil, "empty.png"); err == nil {
		t.Fatal("expected error for empty file")
	}
}

func TestProcessLogoAcceptsSanitizedSVG(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="url(#g)"/><defs><linearGradient id="g"><stop offset="0" stop-color="#000"/></linearGradient></defs></svg>`)
	out, err := ProcessLogo(svg, "Logo.svg")
	if err != nil {
		t.Fatalf("expected valid svg accepted, got %v", err)
	}
	if out.MimeType != "image/svg+xml" || out.FileName != "Logo.svg" {
		t.Fatalf("unexpected svg output: %+v", out)
	}
	if !bytes.Equal(out.Data, svg) {
		t.Fatal("expected svg stored unmodified")
	}
}

func TestProcessLogoRejectsUnsafeSVG(t *testing.T) {
	cases := map[string]string{
		"script element":   `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"event handler":    `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`,
		"foreignObject":    `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><body xmlns="http://www.w3.org/1999/xhtml">x</body></foreignObject></svg>`,
		"external href":    `<svg xmlns="http://www.w3.org/2000/svg"><image href="https://evil.test/a.png"/></svg>`,
		"javascript href":  `<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><rect/></a></svg>`,
		"doctype entity":   `<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><svg xmlns="http://www.w3.org/2000/svg">&xxe;</svg>`,
		"css @import":      `<svg xmlns="http://www.w3.org/2000/svg"><style>@import url(https://evil.test/a.css);</style></svg>`,
		"external css url": `<svg xmlns="http://www.w3.org/2000/svg"><style>rect{fill:url(https://evil.test/a.svg#x)}</style></svg>`,
		"not svg root":     `<?xml version="1.0"?><html/>`,
		"truncated svg":    `<svg xmlns="http://www.w3.org/2000/svg"><rect>`,
	}
	for name, svg := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ProcessLogo([]byte(svg), "bad.svg"); err == nil {
				t.Fatalf("expected unsafe svg rejected for %s", name)
			}
		})
	}
}

func TestSafeLogoBaseNameStripsPath(t *testing.T) {
	out, err := ProcessLogo(makePNG(t, 20, 20), "../../etc/Passwd.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.ContainsAny(out.FileName, `/\`) || strings.Contains(out.FileName, "..") {
		t.Fatalf("unsafe file name: %q", out.FileName)
	}
	if out.FileName != "Passwd.webp" {
		t.Fatalf("unexpected file name: %q", out.FileName)
	}
}
