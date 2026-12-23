package usecases

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"path/filepath"
	"strings"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"

	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

const (
	MaxLogoUploadBytes = 2 * 1024 * 1024
	MaxLogoDimension   = 1600
	MaxSourceDimension = 10000
)

type ProcessedLogo struct {
	Data     []byte
	MimeType string
	FileName string
	Width    *int
	Height   *int
}

func ProcessLogo(raw []byte, originalName string) (ProcessedLogo, error) {
	if len(raw) == 0 {
		return ProcessedLogo{}, fmt.Errorf("%w: file logo kosong", sharedentities.ErrValidation)
	}
	if len(raw) > MaxLogoUploadBytes {
		return ProcessedLogo{}, fmt.Errorf("%w: ukuran logo maksimal 2 MB", sharedentities.ErrValidation)
	}
	base := safeLogoBaseName(originalName)

	if isSVG(raw) {
		if err := validateSVG(raw); err != nil {
			return ProcessedLogo{}, fmt.Errorf("%w: %v", sharedentities.ErrValidation, err)
		}
		return ProcessedLogo{
			Data:     raw,
			MimeType: "image/svg+xml",
			FileName: base + ".svg",
		}, nil
	}

	img, format, err := decodeRaster(raw)
	if err != nil {
		return ProcessedLogo{}, fmt.Errorf("%w: format gambar tidak didukung atau file rusak (%v)", sharedentities.ErrValidation, err)
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 || w > MaxSourceDimension || h > MaxSourceDimension {
		return ProcessedLogo{}, fmt.Errorf("%w: dimensi logo tidak valid", sharedentities.ErrValidation)
	}

	outW, outH := fitWithin(w, h, MaxLogoDimension)
	canvas := image.NewNRGBA(image.Rect(0, 0, outW, outH))
	if outW == w && outH == h {
		draw.Draw(canvas, canvas.Bounds(), img, bounds.Min, draw.Src)
	} else {
		draw.CatmullRom.Scale(canvas, canvas.Bounds(), img, bounds, draw.Over, nil)
	}

	var buf bytes.Buffer
	if err := nativewebp.Encode(&buf, canvas, &nativewebp.Options{
		CompressionLevel: nativewebp.BestCompression,
	}); err != nil {
		return ProcessedLogo{}, fmt.Errorf("konversi logo ke webp: %w", err)
	}
	_ = format
	return ProcessedLogo{
		Data:     buf.Bytes(),
		MimeType: "image/webp",
		FileName: base + ".webp",
		Width:    &outW,
		Height:   &outH,
	}, nil
}

func fitWithin(w, h, maxSide int) (int, int) {
	if w <= maxSide && h <= maxSide {
		return w, h
	}
	if w >= h {
		return maxSide, max(1, h*maxSide/w)
	}
	return max(1, w*maxSide/h), maxSide
}

func decodeRaster(raw []byte) (image.Image, string, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxSourceDimension || cfg.Height > MaxSourceDimension {
		return nil, "", fmt.Errorf("dimensi gambar melebihi batas")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", err
	}
	return img, format, nil
}

func safeLogoBaseName(raw string) string {
	base := strings.TrimSuffix(filepath.Base(strings.TrimSpace(raw)), filepath.Ext(raw))
	base = strings.Map(func(r rune) rune {
		if r < 32 || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, base)
	if base == "" || base == "." || base == ".." {
		return "logo"
	}
	return base
}

func isSVG(raw []byte) bool {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}))
	if len(trimmed) == 0 || trimmed[0] != '<' {
		return false
	}
	lower := strings.ToLower(string(trimmed))
	if len(lower) > 8192 {
		lower = lower[:8192]
	}
	return strings.HasPrefix(lower, "<svg") ||
		strings.HasPrefix(lower, "<?xml") ||
		strings.HasPrefix(lower, "<!--") ||
		strings.HasPrefix(lower, "<!doctype svg")
}

var forbiddenSVGElements = map[string]struct{}{
	"script": {}, "foreignobject": {}, "iframe": {}, "embed": {}, "object": {},
	"animate": {}, "animatemotion": {}, "animatetransform": {}, "set": {},
	"handler": {}, "listener": {}, "audio": {}, "video": {}, "canvas": {},
}

func validateSVG(raw []byte) error {
	if len(raw) > 512*1024 {
		return fmt.Errorf("ukuran SVG maksimal 512 KB")
	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = true
	rootSeen := false
	rootClosed := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("SVG tidak valid: %v", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			return fmt.Errorf("SVG tidak boleh berisi DOCTYPE/ENTITY")
		case xml.ProcInst:
			if !strings.EqualFold(t.Target, "xml") {
				return fmt.Errorf("SVG tidak boleh berisi processing instruction")
			}
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if !rootSeen {
				if local != "svg" {
					return fmt.Errorf("elemen root SVG harus <svg>")
				}
				rootSeen = true
			}
			if _, bad := forbiddenSVGElements[local]; bad {
				return fmt.Errorf("elemen <%s> tidak diizinkan di SVG", t.Name.Local)
			}
			for _, attr := range t.Attr {
				name := strings.ToLower(attr.Name.Local)
				if strings.HasPrefix(name, "on") {
					return fmt.Errorf("atribut event %q tidak diizinkan di SVG", attr.Name.Local)
				}
				if err := validateSVGAttr(name, attr.Value); err != nil {
					return err
				}
			}
		case xml.CharData:
			if err := validateSVGText(string(t)); err != nil {
				return err
			}
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, "svg") {
				rootClosed = true
			}
		}
	}
	if !rootSeen || !rootClosed {
		return fmt.Errorf("SVG tidak lengkap")
	}
	return nil
}

func validateSVGAttr(name, value string) error {
	lower := strings.ToLower(strings.TrimSpace(value))
	compact := strings.ReplaceAll(strings.ReplaceAll(lower, "\n", ""), "\r", "")
	compact = strings.ReplaceAll(strings.ReplaceAll(compact, "\t", ""), " ", "")
	if strings.Contains(compact, "javascript:") || strings.Contains(compact, "vbscript:") ||
		strings.Contains(compact, "data:text/html") || strings.Contains(compact, "expression(") ||
		strings.Contains(compact, "@import") {
		return fmt.Errorf("nilai atribut SVG berbahaya ditolak")
	}
	if name == "href" || name == "src" || name == "action" || name == "formaction" {
		if compact != "" && !strings.HasPrefix(compact, "#") {
			return fmt.Errorf("referensi eksternal di SVG tidak diizinkan")
		}
	}
	if strings.Contains(compact, "url(") {
		rest := compact
		for {
			idx := strings.Index(rest, "url(")
			if idx < 0 {
				break
			}
			after := rest[idx+4:]
			if !strings.HasPrefix(after, "#") && !strings.HasPrefix(after, "'#") && !strings.HasPrefix(after, "\"#") {
				return fmt.Errorf("url() eksternal di SVG tidak diizinkan")
			}
			rest = after
		}
	}
	return nil
}

func validateSVGText(value string) error {
	compact := strings.ToLower(value)
	compact = strings.ReplaceAll(strings.ReplaceAll(compact, "\n", ""), "\r", "")
	compact = strings.ReplaceAll(strings.ReplaceAll(compact, "\t", ""), " ", "")
	if strings.Contains(compact, "@import") || strings.Contains(compact, "javascript:") ||
		strings.Contains(compact, "expression(") {
		return fmt.Errorf("konten berbahaya di SVG ditolak")
	}
	rest := compact
	for {
		idx := strings.Index(rest, "url(")
		if idx < 0 {
			break
		}
		after := rest[idx+4:]
		if !strings.HasPrefix(after, "#") && !strings.HasPrefix(after, "'#") && !strings.HasPrefix(after, "\"#") {
			return fmt.Errorf("url() eksternal di SVG tidak diizinkan")
		}
		rest = after
	}
	return nil
}

// Keep imports used by image.DecodeConfig registrations explicit.
var (
	_ = png.Decode
	_ = jpeg.Decode
	_ = gif.Decode
	_ = webp.Decode
	_ = bmp.Decode
	_ = tiff.Decode
)
