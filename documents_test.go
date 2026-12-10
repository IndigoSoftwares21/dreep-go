package dreep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConvertDocument(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/convert" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		fields, data, err := parseMultipart(r)
		if err != nil || string(data) != "PDFDATA" {
			t.Errorf("data=%q err=%v", data, err)
		}
		want := map[string]string{"format": "png", "page": "2", "folder": "decks", "autoCreateFolders": "false"}
		for k, v := range want {
			if fields[k] != v {
				t.Errorf("field %s = %q, want %q", k, fields[k], v)
			}
		}
		if _, ok := fields["key"]; ok {
			t.Errorf("empty key sent: %v", fields)
		}
		w.WriteHeader(http.StatusCreated)
		writeEnvelope(w, map[string]any{"asset": map[string]any{
			"id": "doc_1", "folderId": "f1", "filename": "deck.png", "format": "png",
			"mimetype": "image/png", "sizeBytes": 2048, "status": "ready", "url": "u",
		}})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	doc, err := c.ConvertDocument(context.Background(), strings.NewReader("PDFDATA"), "deck.pdf", ConvertDocumentOptions{
		Format:            FormatPNG,
		Page:              2,
		Destination:       Destination{Folder: "decks"},
		AutoCreateFolders: Ptr(false),
	})
	if err != nil {
		t.Fatalf("ConvertDocument: %v", err)
	}
	if doc.ID != "doc_1" || doc.Filename != "deck.png" || doc.SizeBytes.Int64() != 2048 ||
		doc.Status != "ready" || doc.FolderID != "f1" {
		t.Errorf("doc = %+v", doc)
	}
}

func TestConvertDocumentProcessingIsNotAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		writeEnvelope(w, map[string]any{"asset": map[string]any{
			"id": "doc_2", "status": "processing", "sizeBytes": 0,
		}})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	doc, err := c.ConvertDocument(context.Background(), strings.NewReader("D"), "manual.pdf",
		ConvertDocumentOptions{Format: FormatDOCX})
	if err != nil {
		t.Fatalf("ConvertDocument: %v", err)
	}
	if doc.Status != "processing" {
		t.Errorf("doc = %+v", doc)
	}
}

func TestConvertDocumentValidation(t *testing.T) {
	c, _ := New("k")
	ctx := context.Background()
	if _, err := c.ConvertDocument(ctx, strings.NewReader("D"), "a.docx", ConvertDocumentOptions{}); err == nil {
		t.Error("want error for missing format")
	}
	if _, err := c.ConvertDocument(ctx, strings.NewReader("D"), "a.docx", ConvertDocumentOptions{
		Format: FormatPDF, Destination: Destination{Folder: "a", FolderID: "b"},
	}); err == nil {
		t.Error("want error for conflicting destination")
	}
}

func TestConvertDocumentIsNeverRetried(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		parseMultipart(r)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL), WithRetryBaseDelay(0))
	_, err := c.ConvertDocument(context.Background(), strings.NewReader("D"), "a.docx",
		ConvertDocumentOptions{Format: FormatPDF})
	if err == nil || calls != 1 {
		t.Errorf("calls=%d err=%v", calls, err)
	}
}
