package report

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/auth"
)

type stubAuth struct {
	user auth.User
	err  error
}

func (a *stubAuth) CurrentUser(*http.Request) (auth.User, error) {
	return a.user, a.err
}

type stubStore struct {
	lastInput CreateInput
	out       CreatedReport
	err       error
}

func (s *stubStore) CreateReport(_ context.Context, input CreateInput) (CreatedReport, error) {
	s.lastInput = input
	if s.err != nil {
		return CreatedReport{}, s.err
	}
	return s.out, nil
}

type stubEvidenceStore struct {
	saved [][]byte
	exts  []string
}

func (e *stubEvidenceStore) SavePrivate(sanitized []byte, ext string) (string, error) {
	e.saved = append(e.saved, sanitized)
	e.exts = append(e.exts, ext)
	return "private://evidence/test" + ext, nil
}

type stubLimiter struct {
	allowed bool
	err     error
}

func (l *stubLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return l.allowed, l.err
}

func makeJPEGWithExif(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	raw := buf.Bytes()
	exif := []byte("Exif\x00\x00SECRET_CAMERA_ID")
	app1 := make([]byte, 4+len(exif))
	app1[0] = 0xFF
	app1[1] = 0xE1
	binary.BigEndian.PutUint16(app1[2:4], uint16(len(exif)+2))
	copy(app1[4:], exif)
	out := append([]byte{}, raw[:2]...)
	out = append(out, app1...)
	out = append(out, raw[2:]...)
	return out
}

func TestCreateReportStripsExifAndDefaultsPending(t *testing.T) {
	now := time.Date(2026, 12, 15, 3, 0, 0, 0, time.UTC)
	store := &stubStore{
		out: CreatedReport{
			ReportID:         "00000000-0000-0000-0000-000000000011",
			EntityType:       "PHONE_WA",
			NormalizedValue:  "6281234567890",
			ModerationStatus: "PENDING",
			CreatedAt:        now,
		},
	}
	evStore := &stubEvidenceStore{}
	h := NewHandler(
		&stubAuth{user: auth.User{ID: "user-1", Role: "USER"}},
		store,
		evStore,
		&stubLimiter{allowed: true},
		10,
		time.Minute,
	)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("query", "0812-3456-7890")
	_ = writer.WriteField("scamCategory", "Penipuan Marketplace")
	_ = writer.WriteField("lossAmount", "500000")
	_ = writer.WriteField("incidentDate", "2026-12-10")
	_ = writer.WriteField("chronology", "Penjual tidak mengirim barang setelah transfer.")
	part, _ := writer.CreateFormFile("evidence", "bukti.jpg")
	_, _ = part.Write(makeJPEGWithExif(t))
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/reports", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
	var out CreatedReport
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out.ModerationStatus != "PENDING" {
		t.Fatalf("expected PENDING, got %s", out.ModerationStatus)
	}
	if len(evStore.saved) != 1 || bytes.Contains(evStore.saved[0], []byte("SECRET_CAMERA_ID")) {
		t.Fatalf("expected EXIF to be stripped before saving")
	}
	if store.lastInput.Entity.NormalizedValue != "6281234567890" {
		t.Fatalf("unexpected normalized value: %s", store.lastInput.Entity.NormalizedValue)
	}
}

func TestCreateReportAuthAndDuplicate(t *testing.T) {
	hUnauth := NewHandler(&stubAuth{err: auth.ErrNotAuthenticated}, &stubStore{}, &stubEvidenceStore{}, nil, 10, time.Minute)
	res := httptest.NewRecorder()
	hUnauth.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/reports", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.Code)
	}

	hDup := NewHandler(
		&stubAuth{user: auth.User{ID: "user-1", Role: "USER"}},
		&stubStore{err: ErrDuplicateActiveReport},
		&stubEvidenceStore{},
		&stubLimiter{allowed: true},
		10,
		time.Minute,
	)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("query", "081234567890")
	_ = writer.WriteField("scamCategory", "Marketplace")
	_ = writer.WriteField("chronology", "Kronologi lengkap.")
	part, _ := writer.CreateFormFile("evidence", "bukti.jpg")
	_, _ = part.Write(makeJPEGWithExif(t))
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/reports", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res = httptest.NewRecorder()
	hDup.ServeHTTP(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", res.Code)
	}
}
