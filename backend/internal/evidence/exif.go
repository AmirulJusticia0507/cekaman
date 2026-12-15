package evidence

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	MaxFileBytes = 10 << 20 // 10 MiB
	MaxPixels    = 12_000_000
)

var (
	ErrUnsupportedMediaType = errors.New("unsupported image format; only JPEG and PNG are allowed")
	ErrImageTooLarge        = errors.New("image dimensions or size exceed limit")
	ErrInvalidImage         = errors.New("invalid image data")
)

// StripMetadata decodes a JPEG or PNG image and re-encodes it without EXIF, XMP,
// IPTC, GPS, or text metadata chunks.
func StripMetadata(raw []byte) ([]byte, string, error) {
	if len(raw) == 0 {
		return nil, "", ErrInvalidImage
	}
	if len(raw) > MaxFileBytes {
		return nil, "", ErrImageTooLarge
	}

	contentType := http.DetectContentType(raw)
	if contentType != "image/jpeg" && contentType != "image/png" {
		return nil, "", ErrUnsupportedMediaType
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, "", ErrInvalidImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return nil, "", ErrImageTooLarge
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", ErrInvalidImage
	}

	var out bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 88}); err != nil {
			return nil, "", fmt.Errorf("encode sanitized jpeg: %w", err)
		}
		return out.Bytes(), ".jpg", nil
	case "png":
		encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := encoder.Encode(&out, img); err != nil {
			return nil, "", fmt.Errorf("encode sanitized png: %w", err)
		}
		return out.Bytes(), ".png", nil
	default:
		return nil, "", ErrUnsupportedMediaType
	}
}

type Store interface {
	SavePrivate(sanitized []byte, ext string) (string, error)
}

type LocalStore struct {
	dir string
}

func NewLocalStore(dir string) *LocalStore {
	if strings.TrimSpace(dir) == "" {
		dir = filepath.Join("data", "evidence")
	}
	return &LocalStore{dir: dir}
}

func (s *LocalStore) SavePrivate(sanitized []byte, ext string) (string, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return "", fmt.Errorf("create private evidence dir: %w", err)
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate evidence filename: %w", err)
	}
	name := hex.EncodeToString(id[:]) + ext
	target := filepath.Join(s.dir, name)
	if err := os.WriteFile(target, sanitized, 0o600); err != nil {
		return "", fmt.Errorf("write private evidence: %w", err)
	}
	return "private://evidence/" + name, nil
}

func (s *LocalStore) DeletePrivate(privateURL string) error {
	const prefix = "private://evidence/"
	if !strings.HasPrefix(privateURL, prefix) {
		return errors.New("invalid private evidence reference")
	}
	name := strings.TrimPrefix(privateURL, prefix)
	if name == "" || filepath.Base(name) != name || (filepath.Ext(name) != ".jpg" && filepath.Ext(name) != ".png") {
		return errors.New("invalid private evidence filename")
	}
	err := os.Remove(filepath.Join(s.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
