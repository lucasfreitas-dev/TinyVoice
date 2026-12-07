package whatsappcloud

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tinyvoice/backend/internal/messaging"
)

func TestSendAudioUploadsThenSendsVoice(t *testing.T) {
	var uploadedType, uploadedName, auth string
	var sentBody string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		switch {
		case r.URL.Path == "/v22.0/PHONE/media":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("parse form: %v", err)
			}
			uploadedType = r.FormValue("type")
			_, hdr, err := r.FormFile("file")
			if err != nil {
				t.Fatalf("file: %v", err)
			}
			uploadedName = hdr.Filename
			if r.FormValue("messaging_product") != "whatsapp" {
				t.Fatalf("messaging_product=%q", r.FormValue("messaging_product"))
			}
			_, _ = w.Write([]byte(`{"id":"media-1"}`))
		case r.URL.Path == "/v22.0/PHONE/messages":
			b, _ := io.ReadAll(r.Body)
			sentBody = string(b)
			_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.1"}]}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	p := NewProviderWithClient(NewClientWithBase("test-token", "PHONE", "22.0", srv.URL))
	err := p.SendAudio(context.Background(), "5511999999999", messaging.AudioMessage{
		Reader:   io.NopCloser(strings.NewReader("opus-bytes")),
		MimeType: "audio/ogg",
		FileName: "voice.opus",
	})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer test-token" {
		t.Fatalf("auth=%q", auth)
	}
	if uploadedType != "audio/ogg; codecs=opus" {
		t.Fatalf("type=%q", uploadedType)
	}
	if uploadedName != "voice.opus" {
		t.Fatalf("filename=%q", uploadedName)
	}
	if !strings.Contains(sentBody, `"to":"5511999999999"`) || !strings.Contains(sentBody, `"id":"media-1"`) || !strings.Contains(sentBody, `"voice":true`) {
		t.Fatalf("send body=%s", sentBody)
	}
}

func TestSendAudioExplainsCustomerWindow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/media") {
			_, _ = w.Write([]byte(`{"id":"media-1"}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Re-engagement message","code":131047,"fbtrace_id":"abc"}}`))
	}))
	defer srv.Close()

	p := NewProviderWithClient(NewClientWithBase("test-token", "PHONE", "v22.0", srv.URL))
	err := p.SendAudio(context.Background(), "5511999999999", messaging.AudioMessage{
		Reader:   io.NopCloser(strings.NewReader("opus-bytes")),
		MimeType: "audio/ogg",
		FileName: "voice.opus",
	})
	if err == nil || !IsCustomerWindowClosed(err) {
		t.Fatalf("err=%v", err)
	}
}

func TestSendTemplateUsesNameAndLanguage(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v22.0/PHONE/messages" {
			t.Fatalf("path %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.tpl"}]}`))
	}))
	defer srv.Close()

	p := NewProviderWithClient(NewClientWithBase("test-token", "PHONE", "v22.0", srv.URL))
	p.SetTemplate("tinyvoice_new_message", "pt_BR")
	if err := p.SendWindowNotice(context.Background(), "5511999999999"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, `"type":"template"`) || !strings.Contains(body, `"name":"tinyvoice_new_message"`) || !strings.Contains(body, `"code":"pt_BR"`) {
		t.Fatalf("body=%s", body)
	}
}

func TestSendWindowNoticeRequiresTemplateName(t *testing.T) {
	p := NewProviderWithClient(NewClientWithBase("test-token", "PHONE", "v22.0", "http://example.invalid"))
	err := p.SendWindowNotice(context.Background(), "5511999999999")
	if !errors.Is(err, ErrTemplateNotConfigured) {
		t.Fatalf("err=%v", err)
	}
}

func TestDownloadMediaFollowsMetadataURL(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("auth=%q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/v22.0/media-9":
			_, _ = w.Write([]byte(`{"url":"` + srv.URL + `/file","mime_type":"audio/ogg","id":"media-9"}`))
		case "/file":
			w.Header().Set("Content-Type", "audio/ogg")
			_, _ = w.Write([]byte("ogg-bytes"))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	p := NewProviderWithClient(NewClientWithBase("test-token", "PHONE", "v22.0", srv.URL))
	rc, size, mime, err := p.DownloadMedia(context.Background(), "media-9")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	if string(data) != "ogg-bytes" || size != int64(len("ogg-bytes")) || mime != "audio/ogg" {
		t.Fatalf("data=%q size=%d mime=%s", data, size, mime)
	}
}
