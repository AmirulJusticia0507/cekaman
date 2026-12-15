package evidence

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func makeTestImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 10), G: uint8(y * 10), B: 120, A: 255})
		}
	}
	return img
}

func TestStripMetadataJPEG(t *testing.T) {
	var base bytes.Buffer
	if err := jpeg.Encode(&base, makeTestImage(), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encode test jpeg: %v", err)
	}
	raw := base.Bytes()
	// Inject an APP1 EXIF segment immediately after SOI (0xFF 0xD8).
	exifPayload := []byte("Exif\x00\x00GPS_LAT_SECRET_CAMERA_MODEL")
	app1 := make([]byte, 4+len(exifPayload))
	app1[0] = 0xFF
	app1[1] = 0xE1
	binary.BigEndian.PutUint16(app1[2:4], uint16(len(exifPayload)+2))
	copy(app1[4:], exifPayload)

	withExif := append([]byte{}, raw[:2]...)
	withExif = append(withExif, app1...)
	withExif = append(withExif, raw[2:]...)

	cleaned, ext, err := StripMetadata(withExif)
	if err != nil {
		t.Fatalf("StripMetadata failed: %v", err)
	}
	if ext != ".jpg" {
		t.Fatalf("expected .jpg, got %s", ext)
	}
	if bytes.Contains(cleaned, []byte("Exif")) || bytes.Contains(cleaned, []byte("GPS_LAT_SECRET")) {
		t.Fatalf("expected EXIF metadata to be stripped")
	}
	if _, err := jpeg.Decode(bytes.NewReader(cleaned)); err != nil {
		t.Fatalf("cleaned jpeg is not decodable: %v", err)
	}
}

func TestStripMetadataPNG(t *testing.T) {
	var base bytes.Buffer
	if err := png.Encode(&base, makeTestImage()); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	raw := base.Bytes()
	// Insert a tEXt chunk before IEND (last 12 bytes).
	textData := []byte("Author\x00SecretReporterName")
	chunk := make([]byte, 12+len(textData))
	binary.BigEndian.PutUint32(chunk[0:4], uint32(len(textData)))
	copy(chunk[4:8], []byte("tEXt"))
	copy(chunk[8:8+len(textData)], textData)
	crc := crc32.ChecksumIEEE(chunk[4 : 8+len(textData)])
	binary.BigEndian.PutUint32(chunk[8+len(textData):], crc)

	splitAt := len(raw) - 12
	withText := append([]byte{}, raw[:splitAt]...)
	withText = append(withText, chunk...)
	withText = append(withText, raw[splitAt:]...)

	cleaned, ext, err := StripMetadata(withText)
	if err != nil {
		t.Fatalf("StripMetadata failed: %v", err)
	}
	if ext != ".png" {
		t.Fatalf("expected .png, got %s", ext)
	}
	if bytes.Contains(cleaned, []byte("SecretReporterName")) || bytes.Contains(cleaned, []byte("tEXt")) {
		t.Fatalf("expected PNG tEXt metadata to be stripped")
	}
	if _, err := png.Decode(bytes.NewReader(cleaned)); err != nil {
		t.Fatalf("cleaned png is not decodable: %v", err)
	}
}

func TestStripMetadataRejectsUnsupported(t *testing.T) {
	_, _, err := StripMetadata([]byte("<svg>not allowed</svg>"))
	if !errors.Is(err, ErrUnsupportedMediaType) {
		t.Fatalf("expected ErrUnsupportedMediaType, got %v", err)
	}
}
