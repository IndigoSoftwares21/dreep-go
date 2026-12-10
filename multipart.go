package dreep

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
)

// formField is one non-file multipart field. Empty values are skipped.
type formField struct {
	name, value string
}

// postFile streams file plus fields as a multipart POST to path and decodes
// the response into out. The body is written through an io.Pipe, so it is
// never buffered in full and, having no GetBody, is never retried.
func (c *Client) postFile(ctx context.Context, path string, file io.Reader, filename string, fields []formField, out any) error {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		pw.CloseWithError(func() error {
			defer mw.Close()
			fw, err := mw.CreateFormFile("file", filename)
			if err != nil {
				return err
			}
			if _, err := io.Copy(fw, file); err != nil {
				return err
			}
			for _, f := range fields {
				if f.value == "" {
					continue
				}
				if err := mw.WriteField(f.name, f.value); err != nil {
					return err
				}
			}
			return nil
		}())
	}()

	req, err := c.newRequest(ctx, http.MethodPost, c.APIBaseURL+path, pr, mw.FormDataContentType())
	if err != nil {
		pr.Close()
		return err
	}
	return c.do(req, out)
}
