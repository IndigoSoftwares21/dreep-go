package dreep

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// IndexStatus reports where an image's search indexing has got to. It is
// empty when indexing was never requested.
type IndexStatus string

const (
	IndexStatusPending IndexStatus = "pending" // queued, or waiting for the upload to finish
	IndexStatusDone    IndexStatus = "done"
	IndexStatusFailed  IndexStatus = "failed"
	IndexStatusSkipped IndexStatus = "skipped" // the account had no credit left for indexing
)

// IndexedMedia is the result of IndexMedia.
type IndexedMedia struct {
	IndexStatus IndexStatus `json:"indexStatus"`
	// Cached is true when the same image was indexed before; you weren't
	// charged again.
	Cached bool `json:"cached"`
}

// SearchResult is an image found by SearchMedia or FindSimilarMedia: the
// listing shape of MediaAsset (including Tags) plus a Score.
type SearchResult struct {
	MediaAsset
	// Score is how close the match is, up to 1. Similar images usually
	// score 0.8 and up; text matches score much lower, usually 0.2 to 0.35.
	Score float64 `json:"score"`
}

// SearchOptions tunes SearchMedia and FindSimilarMedia. Pass nil for the
// defaults.
type SearchOptions struct {
	// Limit is up to 100; the API defaults to 20.
	Limit int
	// MinScore leaves out matches scoring below this, from 0 to 1. Zero
	// keeps every match.
	MinScore float64
}

func (o *SearchOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.MinScore > 0 {
		q.Set("minScore", formatFloat(o.MinScore))
	}
	return q
}

// IndexMedia indexes a stored image for FindSimilarMedia and SearchMedia.
// Charged per image, unless the same image was indexed before. To index
// uploads as they arrive, set UploadOptions.AutoIndex or
// PresignOptions.AutoIndex instead.
func (c *Client) IndexMedia(ctx context.Context, id string) (*IndexedMedia, error) {
	if id == "" {
		return nil, fmt.Errorf("dreep: media id is required")
	}
	var out IndexedMedia
	if err := c.doJSON(ctx, http.MethodPost, mediaPath(id, "index"), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FindSimilarMedia returns the project's indexed images that look most like
// the image with the given id, best first. The image must be indexed first
// and is not included in its own results. Searching is free; indexing is
// charged per image.
func (c *Client) FindSimilarMedia(ctx context.Context, id string, o *SearchOptions) ([]*SearchResult, error) {
	if id == "" {
		return nil, fmt.Errorf("dreep: media id is required")
	}
	var out struct {
		Assets []*SearchResult `json:"assets"`
	}
	if err := c.doJSON(ctx, http.MethodGet, mediaPath(id, "similar"), o.query(), nil, &out); err != nil {
		return nil, err
	}
	return out.Assets, nil
}

// SearchMedia finds the project's indexed images by a plain-language
// description such as "red shoes on a white background" (up to 300
// characters), best first. Works without tags; only indexed images can
// match. Searching is free; indexing is charged per image.
func (c *Client) SearchMedia(ctx context.Context, query string, o *SearchOptions) ([]*SearchResult, error) {
	if query == "" {
		return nil, fmt.Errorf("dreep: search query is required")
	}
	q := o.query()
	q.Set("q", query)
	var out struct {
		Assets []*SearchResult `json:"assets"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/media/search", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Assets, nil
}
