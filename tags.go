package dreep

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// TagStatus reports where an image's tagging has got to. It is empty when
// tagging was never requested.
type TagStatus string

const (
	TagStatusPending TagStatus = "pending" // queued, or waiting for the upload to finish
	TagStatusDone    TagStatus = "done"
	TagStatusFailed  TagStatus = "failed"
	TagStatusSkipped TagStatus = "skipped" // the account had no credit left for tagging
)

// TagSource says who added a saved tag.
type TagSource string

const (
	TagSourceAI     TagSource = "ai"     // added by Dreep's tagging
	TagSourceManual TagSource = "manual" // added by you through SetMediaTags
)

// TagMatch controls how ListMedia combines several tags.
type TagMatch string

const (
	TagMatchAll TagMatch = "all" // images carrying every tag (the default)
	TagMatchAny TagMatch = "any" // images carrying at least one
)

// ImageTag is a label found in an image. Name is lowercase; Confidence runs
// from 0 to 100.
type ImageTag struct {
	Name       string  `json:"name"`
	Confidence float64 `json:"confidence"`
}

// SavedTag is a tag stored on an image. Confidence is nil for tags you set
// yourself.
type SavedTag struct {
	Name       string    `json:"name"`
	Confidence *float64  `json:"confidence"`
	Source     TagSource `json:"source"`
}

// TaggedImage is the result of TagImage, for an image that is not stored.
type TaggedImage struct {
	Tags []ImageTag `json:"tags"`
	// Cached is true when the same image was tagged before; you weren't
	// charged again.
	Cached bool `json:"cached"`
}

// MediaTags is a stored image's saved tags. TagStatus is empty when tagging
// was never requested.
type MediaTags struct {
	Tags      []SavedTag `json:"tags"`
	TagStatus TagStatus  `json:"tagStatus"`
}

// TaggedMedia is the result of TagMedia: the image's tags after tagging.
type TaggedMedia struct {
	Tags      []SavedTag `json:"tags"`
	TagStatus TagStatus  `json:"tagStatus"`
	// Cached is true when the same image was tagged before; you weren't
	// charged again.
	Cached bool `json:"cached"`
}

// TagCount is one of the project's tags and how many images carry it.
type TagCount struct {
	Name       string `json:"name"`
	ImageCount int    `json:"imageCount"`
}

// TagImageOptions configures TagImage.
type TagImageOptions struct {
	// MinConfidence leaves out tags Dreep is less sure of than this, from 0
	// to 100. Zero keeps every tag.
	MinConfidence float64
}

// TagImage tags an image without storing it. Charged per image, unless the
// same image was tagged before. To keep tags on a stored image, use
// TagMedia. Like every upload, it is never retried automatically.
func (c *Client) TagImage(ctx context.Context, file io.Reader, filename string, o *TagImageOptions) (*TaggedImage, error) {
	if file == nil {
		return nil, fmt.Errorf("dreep: file is required")
	}
	if filename == "" {
		return nil, fmt.Errorf("dreep: filename is required")
	}
	var fields []formField
	if o != nil && o.MinConfidence > 0 {
		fields = append(fields, formField{"minConfidence", formatFloat(o.MinConfidence)})
	}
	var out TaggedImage
	if err := c.postFile(ctx, "/image-tagging", file, filename, fields, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TagMedia tags a stored image now and saves the tags on it. Charged per
// image, unless the same image was tagged before. Tags you set yourself are
// kept. To tag images as they are uploaded, set UploadOptions.AutoTag or
// PresignOptions.AutoTag instead.
func (c *Client) TagMedia(ctx context.Context, id string) (*TaggedMedia, error) {
	if id == "" {
		return nil, fmt.Errorf("dreep: media id is required")
	}
	var out TaggedMedia
	if err := c.doJSON(ctx, http.MethodPost, mediaPath(id, "tags"), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMediaTags returns a stored image's saved tags, and whether background
// tagging has finished. Free.
func (c *Client) GetMediaTags(ctx context.Context, id string) (*MediaTags, error) {
	if id == "" {
		return nil, fmt.Errorf("dreep: media id is required")
	}
	var out MediaTags
	if err := c.doJSON(ctx, http.MethodGet, mediaPath(id, "tags"), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetMediaTags replaces a stored image's tags with tags and returns the
// saved list. Anything not in tags is removed; pass an empty (or nil) slice
// to remove every tag. Up to 50 tags of letters, numbers, spaces and
// hyphens, stored lowercase. Free.
func (c *Client) SetMediaTags(ctx context.Context, id string, tags []string) ([]SavedTag, error) {
	if id == "" {
		return nil, fmt.Errorf("dreep: media id is required")
	}
	if tags == nil {
		tags = []string{} // the API requires a list, never null
	}
	var out struct {
		Tags []SavedTag `json:"tags"`
	}
	in := map[string]any{"tags": tags}
	if err := c.doJSON(ctx, http.MethodPut, mediaPath(id, "tags"), nil, in, &out); err != nil {
		return nil, err
	}
	return out.Tags, nil
}

// ListTagsOptions filters GET /tags.
type ListTagsOptions struct {
	// Search keeps only tags starting with this text, for autocomplete.
	Search string
	// Limit is up to 200; the API defaults to 50.
	Limit int
}

// ListTags returns the project's tags with how many images carry each, most
// used first. Pass nil for the defaults. Free.
func (c *Client) ListTags(ctx context.Context, o *ListTagsOptions) ([]TagCount, error) {
	q := url.Values{}
	if o != nil {
		if o.Search != "" {
			q.Set("q", o.Search)
		}
		if o.Limit > 0 {
			q.Set("limit", strconv.Itoa(o.Limit))
		}
	}
	var out struct {
		Tags []TagCount `json:"tags"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/tags", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Tags, nil
}

// mediaPath builds /media/{id}/{action} with the id path-escaped.
func mediaPath(id, action string) string {
	return "/media/" + url.PathEscape(id) + "/" + action
}
