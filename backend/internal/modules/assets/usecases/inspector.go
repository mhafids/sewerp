package usecases

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/webp"

	"github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
)

const MaxImageDimension = 10000

type InspectedAsset struct {
	Data      []byte
	MimeType  string // "image/webp" or "application/pdf"
	FileName  string
	Width     *int
	Height    *int
	Converted bool
}

// InspectAndNormalizeAsset verifies raw file bytes against declared metadata,
// rejects spoofed/corrupt payloads, converts non-WebP images to WebP, and preserves WebP as-is.
func InspectAndNormalizeAsset(raw []byte, declaredMime string, originalFileName string) (InspectedAsset, error) {
	if len(raw) == 0 {
		return InspectedAsset{}, fmt.Errorf("%w: file kosong", entities.ErrMetadataSpoofed)
	}

	detected := detectMagicMime(raw)
	if detected == "" || detected != declaredMime {
		return InspectedAsset{}, fmt.Errorf("%w: tipe file asli (%q) tidak cocok dengan metadata (%q)", entities.ErrMetadataSpoofed, detected, declaredMime)
	}

	sanitizedName := sanitizeFileName(originalFileName)

	switch detected {
	case "application/pdf":
		if !isValidPDFBytes(raw) {
			return InspectedAsset{}, fmt.Errorf("%w: struktur PDF tidak valid", entities.ErrMetadataSpoofed)
		}
		if !strings.HasSuffix(strings.ToLower(sanitizedName), ".pdf") {
			sanitizedName = strings.TrimSuffix(sanitizedName, filepath.Ext(sanitizedName)) + ".pdf"
		}
		return InspectedAsset{
			Data:      raw,
			MimeType:  "application/pdf",
			FileName:  sanitizedName,
			Converted: false,
		}, nil

	case "image/webp":
		cfg, err := webp.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
			return InspectedAsset{}, fmt.Errorf("%w: gambar WEBP tidak valid atau dimensi melebihi batas", entities.ErrMetadataSpoofed)
		}
		if _, err := webp.Decode(bytes.NewReader(raw)); err != nil {
			return InspectedAsset{}, fmt.Errorf("%w: payload WEBP korup", entities.ErrMetadataSpoofed)
		}
		if !strings.HasSuffix(strings.ToLower(sanitizedName), ".webp") {
			sanitizedName = strings.TrimSuffix(sanitizedName, filepath.Ext(sanitizedName)) + ".webp"
		}
		w, h := cfg.Width, cfg.Height
		// Already WEBP -> DO NOT convert
		return InspectedAsset{
			Data:      raw,
			MimeType:  "image/webp",
			FileName:  sanitizedName,
			Width:     &w,
			Height:    &h,
			Converted: false,
		}, nil

	case "image/png", "image/jpeg", "image/gif":
		img, err := decodeAndValidateImage(raw, detected)
		if err != nil {
			return InspectedAsset{}, err
		}
		bounds := img.Bounds()
		w, h := bounds.Dx(), bounds.Dy()
		var out bytes.Buffer
		if err := nativewebp.Encode(&out, img, nil); err != nil {
			return InspectedAsset{}, fmt.Errorf("convert image to webp: %w", err)
		}
		base := strings.TrimSuffix(sanitizedName, filepath.Ext(sanitizedName))
		if base == "" {
			base = "asset"
		}
		return InspectedAsset{
			Data:      out.Bytes(),
			MimeType:  "image/webp",
			FileName:  base + ".webp",
			Width:     &w,
			Height:    &h,
			Converted: true,
		}, nil

	default:
		return InspectedAsset{}, fmt.Errorf("%w: tipe file %q tidak diizinkan", entities.ErrMetadataSpoofed, detected)
	}
}

func detectMagicMime(raw []byte) string {
	if len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(raw) >= 8 && bytes.Equal(raw[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return "image/png"
	}
	if len(raw) >= 3 && raw[0] == 0xFF && raw[1] == 0xD8 && raw[2] == 0xFF {
		return "image/jpeg"
	}
	if len(raw) >= 6 && (string(raw[:6]) == "GIF87a" || string(raw[:6]) == "GIF89a") {
		return "image/gif"
	}
	if len(raw) >= 5 && string(raw[:5]) == "%PDF-" {
		return "application/pdf"
	}
	ct := http.DetectContentType(raw)
	return ct
}

func isValidPDFBytes(raw []byte) bool {
	if !bytes.HasPrefix(raw, []byte("%PDF-1.")) && !bytes.HasPrefix(raw, []byte("%PDF-2.")) {
		return false
	}
	tailStart := len(raw) - 1024
	if tailStart < 0 {
		tailStart = 0
	}
	return bytes.Contains(raw[tailStart:], []byte("%%EOF"))
}

func decodeAndValidateImage(raw []byte, mimeType string) (image.Image, error) {
	var cfg image.Config
	var err error
	switch mimeType {
	case "image/png":
		cfg, err = png.DecodeConfig(bytes.NewReader(raw))
	case "image/jpeg":
		cfg, err = jpeg.DecodeConfig(bytes.NewReader(raw))
	case "image/gif":
		cfg, err = gif.DecodeConfig(bytes.NewReader(raw))
	default:
		return nil, fmt.Errorf("%w: unsupported image type", entities.ErrMetadataSpoofed)
	}
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
		return nil, fmt.Errorf("%w: dimensi atau header gambar tidak valid", entities.ErrMetadataSpoofed)
	}

	var img image.Image
	switch mimeType {
	case "image/png":
		img, err = png.Decode(bytes.NewReader(raw))
	case "image/jpeg":
		img, err = jpeg.Decode(bytes.NewReader(raw))
	case "image/gif":
		img, err = gif.Decode(bytes.NewReader(raw))
	}
	if err != nil {
		return nil, fmt.Errorf("%w: payload gambar korup", entities.ErrMetadataSpoofed)
	}
	return img, nil
}

func sanitizeFileName(raw string) string {
	base := filepath.Base(strings.TrimSpace(raw))
	base = strings.Map(func(r rune) rune {
		if r < 32 || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, base)
	if base == "" || base == "." || base == ".." {
		return "asset"
	}
	return base
}
