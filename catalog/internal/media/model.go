package media

import "time"

// Slot is the client-facing image payload. The storage key is not exported.
type Slot struct {
	URL         string      `json:"url"`
	ContentType ContentType `json:"content_type"`
}

// Record is a media row. Services pass it to the object store for delete.
type Record struct {
	Key         string
	Type        Type
	Resource    Resource
	ResourceID  uint
	URL         string
	ContentType ContentType
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Slot converts a stored row into the JSON shape.
func (r Record) Slot() Slot {
	return Slot{URL: r.URL, ContentType: r.ContentType}
}

// Upload is a presigned PUT the client must call without Catalog Bearer.
type Upload struct {
	Method    string            `json:"method"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
	ExpiresIn int               `json:"expires_in"`
}

// UploadRequest is the body for POST .../images/{type}/uploads and complete.
type UploadRequest struct {
	ContentType string `json:"content_type" valid:"required"`
}

// ObjectInfo is the result of Head after the client PUT.
type ObjectInfo struct {
	ContentType string
	Size        int64
}
