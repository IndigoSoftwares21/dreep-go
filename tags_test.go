package dreep

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// writeEnvelope answers with the API's {message, data} success wrapper.
func writeEnvelope(w http.ResponseWriter, data any) {
	json.NewEncoder(w).Encode(map[string]any{"message": "ok", "data": data})
}

func TestTagImage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/image-tagging" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		fields, data, err := parseMultipart(r)
		if err != nil || fields["minConfidence"] != "80" || string(data) != "IMG" {
			t.Errorf("fields=%v data=%q err=%v", fields, data, err)
		}
		writeEnvelope(w, map[string]any{
			"tags":   []map[string]any{{"name": "sneaker", "confidence": 98.2}},
			"cached": true,
		})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	res, err := c.TagImage(context.Background(), strings.NewReader("IMG"), "shoe.jpg",
		&TagImageOptions{MinConfidence: 80})
	if err != nil {
		t.Fatalf("TagImage: %v", err)
	}
	if len(res.Tags) != 1 || res.Tags[0].Name != "sneaker" || res.Tags[0].Confidence != 98.2 || !res.Cached {
		t.Errorf("result = %+v", res)
	}
	if _, err := c.TagImage(context.Background(), nil, "x.jpg", nil); err == nil {
		t.Error("want error for nil file")
	}
}

func TestTagImageOmitsZeroMinConfidence(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields, _, _ := parseMultipart(r)
		if _, ok := fields["minConfidence"]; ok {
			t.Errorf("minConfidence sent: %v", fields)
		}
		writeEnvelope(w, map[string]any{"tags": []any{}, "cached": false})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	if _, err := c.TagImage(context.Background(), strings.NewReader("IMG"), "a.png", nil); err != nil {
		t.Fatalf("TagImage: %v", err)
	}
}

func TestMediaTagsEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/media/med_1/tags", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			writeEnvelope(w, map[string]any{
				"tagStatus": "done",
				"cached":    false,
				"tags": []map[string]any{
					{"name": "sneaker", "confidence": 98.2, "source": "ai"},
				},
			})
		case http.MethodGet:
			writeEnvelope(w, map[string]any{
				"tagStatus": nil,
				"tags": []map[string]any{
					{"name": "summer sale", "confidence": nil, "source": "manual"},
				},
			})
		case http.MethodPut:
			if ct := r.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			tags, ok := in["tags"].([]any)
			if !ok {
				t.Errorf("tags must be a JSON list, got %v", in)
			}
			saved := []map[string]any{}
			for _, tg := range tags {
				saved = append(saved, map[string]any{"name": tg, "confidence": nil, "source": "manual"})
			}
			writeEnvelope(w, map[string]any{"tags": saved})
		default:
			t.Errorf("method = %s", r.Method)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	ctx := context.Background()

	tagged, err := c.TagMedia(ctx, "med_1")
	if err != nil {
		t.Fatalf("TagMedia: %v", err)
	}
	if tagged.TagStatus != TagStatusDone || tagged.Cached || len(tagged.Tags) != 1 ||
		tagged.Tags[0].Source != TagSourceAI || tagged.Tags[0].Confidence == nil || *tagged.Tags[0].Confidence != 98.2 {
		t.Errorf("tagged = %+v", tagged)
	}

	got, err := c.GetMediaTags(ctx, "med_1")
	if err != nil {
		t.Fatalf("GetMediaTags: %v", err)
	}
	if got.TagStatus != "" || len(got.Tags) != 1 || got.Tags[0].Confidence != nil || got.Tags[0].Source != TagSourceManual {
		t.Errorf("tags = %+v", got)
	}

	saved, err := c.SetMediaTags(ctx, "med_1", []string{"red shoe", "summer sale"})
	if err != nil {
		t.Fatalf("SetMediaTags: %v", err)
	}
	if len(saved) != 2 || saved[0].Name != "red shoe" {
		t.Errorf("saved = %+v", saved)
	}

	cleared, err := c.SetMediaTags(ctx, "med_1", nil)
	if err != nil {
		t.Fatalf("SetMediaTags(nil): %v", err)
	}
	if len(cleared) != 0 {
		t.Errorf("cleared = %+v", cleared)
	}

	if _, err := c.TagMedia(ctx, ""); err == nil {
		t.Error("want error for empty id")
	}
}

func TestListTags(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/tags" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		if q := r.URL.Query(); q.Get("q") != "sne" || q.Get("limit") != "50" {
			t.Errorf("query = %v", q)
		}
		writeEnvelope(w, map[string]any{
			"tags": []map[string]any{{"name": "sneaker", "imageCount": 12}},
		})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	tags, err := c.ListTags(context.Background(), &ListTagsOptions{Search: "sne", Limit: 50})
	if err != nil {
		t.Fatalf("ListTags: %v", err)
	}
	if len(tags) != 1 || tags[0].Name != "sneaker" || tags[0].ImageCount != 12 {
		t.Errorf("tags = %+v", tags)
	}
}

func TestListMediaTagFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("tags") != "dog,beach" || q.Get("match") != "any" {
			t.Errorf("query = %v", q)
		}
		writeEnvelope(w, map[string]any{
			"assets": []map[string]any{{
				"id": "med_1", "assetType": "image", "tags": []string{"dog", "beach"},
			}},
			"pagination": map[string]int{"page": 1, "limit": 20, "total": 1},
		})
	}))
	defer srv.Close()

	c, _ := New("k", WithAPIBaseURL(srv.URL))
	page, err := c.ListMedia(context.Background(), &ListMediaOptions{
		Tags:  []string{"dog", "beach"},
		Match: TagMatchAny,
	})
	if err != nil {
		t.Fatalf("ListMedia: %v", err)
	}
	if len(page.Assets) != 1 || strings.Join(page.Assets[0].Tags, ",") != "dog,beach" {
		t.Errorf("assets = %+v", page.Assets)
	}

	n := 0
	err = c.ListAllMedia(context.Background(), &ListMediaOptions{Tags: []string{"dog", "beach"}, Match: TagMatchAny},
		func(*MediaAsset) error { n++; return nil })
	if err != nil || n != 1 {
		t.Errorf("ListAllMedia n=%d err=%v", n, err)
	}
}
