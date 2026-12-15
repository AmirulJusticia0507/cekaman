package dispute

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AmirulJusticia0507/cekaman/backend/internal/captcha"
)

type stubStore struct {
	lastInput CreateInput
	ticket    CreatedTicket
	err       error
}

func (s *stubStore) CreateDispute(_ context.Context, input CreateInput) (CreatedTicket, error) {
	s.lastInput = input
	if s.err != nil {
		return CreatedTicket{}, s.err
	}
	return s.ticket, nil
}

type stubLimiter struct {
	allowed bool
	err     error
}

type stubCaptchaVerifier struct {
	token string
	err   error
	calls int
}

func (s *stubCaptchaVerifier) Verify(_ context.Context, token string) error {
	s.calls++
	s.token = token
	return s.err
}

type stubEvidenceStore struct {
	saved int
	data  []byte
	ext   string
}

func (s *stubEvidenceStore) SavePrivate(data []byte, ext string) (string, error) {
	s.saved++
	s.data = append([]byte(nil), data...)
	s.ext = ext
	return "private://evidence/test" + ext, nil
}

func (l *stubLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return l.allowed, l.err
}

func TestCreateDisputeSuccess(t *testing.T) {
	now := time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC)
	store := &stubStore{
		ticket: CreatedTicket{
			TicketID:        "00000000-0000-0000-0000-000000000001",
			EntityType:      "PHONE_WA",
			NormalizedValue: "6281234567890",
			Status:          "OPEN",
			CreatedAt:       now,
		},
	}
	captcha := &stubCaptchaVerifier{}
	h := NewHandler(store, &stubLimiter{allowed: true}, 10, time.Minute, captcha)

	payload := `{
		"query": "0812-3456-7890",
		"claimantName": "Budi Santoso",
		"claimantContact": "budi@example.id",
		"rebuttalChronology": "Nomor ini milik usaha resmi dan transaksi sudah diselesaikan.",
		"rebuttalProofUrls": ["https://example.id/bukti-resi.png"],
		"recaptchaToken": "captcha-test-token"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(payload))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
	var out CreatedTicket
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if out.Status != "OPEN" || out.TicketID == "" {
		t.Fatalf("unexpected response: %+v", out)
	}
	if store.lastInput.Entity.NormalizedValue != "6281234567890" {
		t.Fatalf("expected normalized phone 6281234567890, got %s", store.lastInput.Entity.NormalizedValue)
	}
	if captcha.calls != 1 || captcha.token != "captcha-test-token" {
		t.Fatalf("CAPTCHA token was not verified: %+v", captcha)
	}
}

func TestCreateDisputeAcceptsOptionalPrivateImageUpload(t *testing.T) {
	store := &stubStore{ticket: CreatedTicket{TicketID: "ticket-1", Status: "OPEN"}}
	uploads := &stubEvidenceStore{}
	h := NewHandler(store, &stubLimiter{allowed: true}, 10, time.Minute, &stubCaptchaVerifier{})
	h.SetEvidenceStore(uploads)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	fields := map[string]string{
		"query": "081234567890", "claimantName": "Budi", "claimantContact": "budi@example.id",
		"rebuttalChronology": "Klarifikasi transaksi dan bukti terlampir.",
		"recaptchaToken":     "captcha-test-token",
	}
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	filePart, err := writer.CreateFormFile("proofEvidence", "receipt.png")
	if err != nil {
		t.Fatal(err)
	}
	var pngData bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 80, G: 120, B: 160, A: 255})
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	if _, err := filePart.Write(pngData.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/disputes", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
	if uploads.saved != 1 || uploads.ext != ".png" || len(uploads.data) == 0 {
		t.Fatalf("uploaded evidence was not privately sanitized and saved: %+v", uploads)
	}
	if len(store.lastInput.RebuttalProofURLs) != 1 || !strings.HasPrefix(store.lastInput.RebuttalProofURLs[0], "private://evidence/") {
		t.Fatalf("private upload reference not attached to dispute: %+v", store.lastInput.RebuttalProofURLs)
	}
}

func TestCreateDisputeValidationAndErrors(t *testing.T) {
	h := NewHandler(&stubStore{}, &stubLimiter{allowed: true}, 10, time.Minute)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/disputes", nil))
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"invalid","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"]}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid query, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["ftp://bad.example/1.png"]}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid proof URL, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://127.0.0.1/1.png"]}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for IP literal proof URL, got %d", res.Code)
	}

	res = httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"],"website":"http://spam.bot"}`)))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for honeypot field, got %d", res.Code)
	}

	hLimited := NewHandler(&stubStore{}, &stubLimiter{allowed: false}, 10, time.Minute)
	res = httptest.NewRecorder()
	hLimited.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"]}`)))
	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", res.Code)
	}

	hErr := NewHandler(&stubStore{err: errors.New("db down")}, nil, 10, time.Minute, &stubCaptchaVerifier{})
	res = httptest.NewRecorder()
	hErr.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", bytes.NewBufferString(`{"query":"081234567890","claimantName":"A","claimantContact":"B","rebuttalChronology":"C","rebuttalProofUrls":["https://example.com/1.png"]}`)))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", res.Code)
	}
}

func TestCreateDisputeRequiresValidCaptchaBeforeSaving(t *testing.T) {
	payload := `{"query":"081234567890","claimantName":"A","claimantContact":"a@example.id","rebuttalChronology":"Klarifikasi","rebuttalProofUrls":["https://example.com/proof"],"recaptchaToken":"captcha-test-token"}`
	for _, test := range []struct {
		name       string
		verifier   CaptchaVerifier
		wantStatus int
	}{
		{name: "missing verifier", wantStatus: http.StatusServiceUnavailable},
		{name: "rejected token", verifier: &stubCaptchaVerifier{err: captcha.ErrRejected}, wantStatus: http.StatusBadRequest},
		{name: "verification unavailable", verifier: &stubCaptchaVerifier{err: captcha.ErrUnavailable}, wantStatus: http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &stubStore{ticket: CreatedTicket{TicketID: "ticket-1", Status: "OPEN"}}
			h := NewHandler(store, &stubLimiter{allowed: true}, 10, time.Minute, test.verifier)
			res := httptest.NewRecorder()
			h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/v1/disputes", strings.NewReader(payload)))
			if res.Code != test.wantStatus {
				t.Fatalf("expected %d, got %d: %s", test.wantStatus, res.Code, res.Body.String())
			}
			if store.lastInput.Entity.Type != "" {
				t.Fatal("dispute was saved without successful CAPTCHA verification")
			}
		})
	}
}
