package dreep

import (
	"context"
	"fmt"
	"io"
	"strconv"
)

// ConvertDocumentOptions configures ConvertDocument.
type ConvertDocumentOptions struct {
	// Format is required. Documents convert within their family (FormatPDF,
	// FormatDOCX, FormatODT, FormatRTF, FormatXLSX, FormatODS, FormatCSV,
	// FormatPPTX, FormatODP); PDFs convert to FormatDOCX, FormatPNG or
	// FormatJPEG.
	Format Format

	// Page picks which PDF page to render when converting to FormatPNG or
	// FormatJPEG. Zero means page 1; leave it zero for other formats.
	Page int

	// Destination names where the result is saved. Empty saves it in the
	// project's default folder.
	Destination

	AutoCreateFolders *bool
}

// ConvertedDocument is a converted document, saved as a new asset.
type ConvertedDocument struct {
	ID string `json:"id"`
	// URL is the delivery URL. It answers 202 while Status is "processing".
	URL string `json:"url"`
	// Filename is the original name with the new extension, e.g.
	// "contract.pdf".
	Filename string `json:"filename"`
	Format   string `json:"format"`
	Mimetype string `json:"mimetype"`
	// SizeBytes is 0 while still processing.
	SizeBytes flexInt64 `json:"sizeBytes"`
	// Status is "ready", or "processing" when the conversion took longer
	// than the request waited (about two minutes).
	Status   string `json:"status"`
	FolderID string `json:"folderId"`
}

// ConvertDocument uploads a document and converts it - Word to PDF, PDF to
// Word, a spreadsheet to CSV, a PDF page to an image - storing the result as
// a new asset. Each conversion counts toward the plan's monthly document
// conversions. Like every upload, it is never retried automatically.
func (c *Client) ConvertDocument(ctx context.Context, file io.Reader, filename string, o ConvertDocumentOptions) (*ConvertedDocument, error) {
	if file == nil {
		return nil, fmt.Errorf("dreep: file is required")
	}
	if filename == "" {
		return nil, fmt.Errorf("dreep: filename is required")
	}
	if o.Format == "" {
		return nil, fmt.Errorf("dreep: ConvertDocumentOptions.Format is required")
	}
	if err := o.Destination.validate(); err != nil {
		return nil, err
	}
	fields := []formField{
		{"format", string(o.Format)},
		{"folder", o.Destination.Folder},
		{"key", o.Destination.Key},
		{"folderId", o.Destination.FolderID},
	}
	if o.Page > 0 {
		fields = append(fields, formField{"page", strconv.Itoa(o.Page)})
	}
	if o.AutoCreateFolders != nil {
		fields = append(fields, formField{"autoCreateFolders", strconv.FormatBool(*o.AutoCreateFolders)})
	}
	// The API wraps the result as {"asset": {...}}.
	var out struct {
		Asset ConvertedDocument `json:"asset"`
	}
	if err := c.postFile(ctx, "/convert", file, filename, fields, &out); err != nil {
		return nil, err
	}
	return &out.Asset, nil
}
