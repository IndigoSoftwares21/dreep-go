package dreep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIndexMedia(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/media/med_1/index" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		writeEnvelope(w, map[string]any{"indexStatus": "done", "cached": true})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	res, err := c.IndexMedia(context.Background(), "med_1")
	if err != nil {
		t.Fatalf("IndexMedia: %v", err)
	}
	if res.IndexStatus != IndexStatusDone || !res.Cached {
		t.Errorf("result = %+v", res)
	}
}

var searchAssets = map[string]any{
	"assets": []map[string]any{{
		"id": "med_2", "filename": "red-sneaker.jpg", "url": "u", "type": "image/jpeg",
		"sizeBytes": "56696", "assetType": "image", "folder": "products",
		"tags": []string{"sneaker", "red"}, "score": 0.31,
	}},
}

func TestFindSimilarMedia(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/media/med_1/similar" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		if q := r.URL.Query(); q.Get("limit") != "8" || q.Get("minScore") != "0.8" {
			t.Errorf("query = %v", q)
		}
		writeEnvelope(w, searchAssets)
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	res, err := c.FindSimilarMedia(context.Background(), "med_1", &SearchOptions{Limit: 8, MinScore: 0.8})
	if err != nil {
		t.Fatalf("FindSimilarMedia: %v", err)
	}
	if len(res) != 1 || res[0].ID != "med_2" || res[0].Score != 0.31 ||
		res[0].SizeBytes.Int64() != 56696 || len(res[0].Tags) != 2 {
		t.Errorf("results = %+v", res)
	}
}

func TestSearchMedia(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/media/search" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("q") != "red sneakers on a white background" || q.Get("limit") != "" || q.Get("minScore") != "" {
			t.Errorf("query = %v", q)
		}
		writeEnvelope(w, searchAssets)
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	res, err := c.SearchMedia(context.Background(), "red sneakers on a white background", nil)
	if err != nil {
		t.Fatalf("SearchMedia: %v", err)
	}
	if len(res) != 1 || res[0].Filename != "red-sneaker.jpg" || res[0].Folder != "products" {
		t.Errorf("results = %+v", res)
	}
	if _, err := c.SearchMedia(context.Background(), "", nil); err == nil {
		t.Error("want error for empty query")
	}
}

func TestSearchRetriesOn503(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeEnvelope(w, searchAssets)
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL), WithRetryBaseDelay(0))
	if _, err := c.SearchMedia(context.Background(), "dog", nil); err != nil || calls != 2 {
		t.Errorf("calls=%d err=%v", calls, err)
	}
}
