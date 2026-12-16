package upload

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
)

func TestDetectVideoMIME(t *testing.T) {
	mp4 := []byte{0x00, 0x00, 0x00, 0x20, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm', 0x00, 0x00}
	if mime, ext, ok := DetectVideoMIME(mp4); !ok || mime != "video/mp4" || ext != ".mp4" {
		t.Fatalf("MP4 detection failed: mime=%q ext=%q ok=%v", mime, ext, ok)
	}

	mov := []byte{0x00, 0x00, 0x00, 0x14, 'f', 't', 'y', 'p', 'q', 't', ' ', ' ', 0x00}
	if mime, ext, ok := DetectVideoMIME(mov); !ok || mime != "video/quicktime" || ext != ".mov" {
		t.Fatalf("MOV detection failed: mime=%q ext=%q ok=%v", mime, ext, ok)
	}

	webm := []byte{0x1A, 0x45, 0xDF, 0xA3, 0x9F, 0x42, 0x86, 0x81, 0x01, 0x42, 0xF7, 0x81}
	if mime, ext, ok := DetectVideoMIME(webm); !ok || mime != "video/webm" || ext != ".webm" {
		t.Fatalf("WebM detection failed: mime=%q ext=%q ok=%v", mime, ext, ok)
	}

	spoofed := []byte("<html><script>alert(1)</script></html>")
	if _, _, ok := DetectVideoMIME(spoofed); ok {
		t.Fatalf("expected spoofed HTML bytes to be rejected")
	}

	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}
	if _, _, ok := DetectVideoMIME(png); ok {
		t.Fatalf("expected PNG image bytes to not match video MIME")
	}
}

func TestUploadVideoRejectsSpoofedBytes(t *testing.T) {
	h := NewUploadHandler(nil)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, err := w.CreateFormFile("file", "fake.mp4")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte("not-a-real-mp4-video-payload"))
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/upload/video?folder=reels", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, uuid.New())
	ctx = context.WithValue(ctx, middleware.UserRoleKey, "merchant")
	rec := httptest.NewRecorder()

	h.UploadVideo(rec, req.WithContext(ctx))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for spoofed video, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestUploadVideoRejectsCustomerRole(t *testing.T) {
	h := NewUploadHandler(nil)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, _ := w.CreateFormFile("file", "clip.mp4")
	_, _ = fw.Write([]byte{0x00, 0x00, 0x00, 0x20, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'})
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/upload/video?folder=reels", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, uuid.New())
	ctx = context.WithValue(ctx, middleware.UserRoleKey, "customer")
	rec := httptest.NewRecorder()

	h.UploadVideo(rec, req.WithContext(ctx))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for customer role, got %d", rec.Code)
	}
}
