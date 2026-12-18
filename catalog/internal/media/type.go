package media

import "strings"

// Type is a named image slot or a later gallery row.
type Type string

// Supported image types in Phase 3.
const (
	// TypeThumbnail is the type for thumbnail images.
	TypeThumbnail Type = "thumbnail"
	// TypeCover is the type for cover images.
	TypeCover Type = "cover"
)

// Valid reports whether t is a supported image type.
func (t Type) Valid() bool {
	switch t {
	case TypeThumbnail, TypeCover:
		return true
	default:
		return false
	}
}

// Resource identifies which catalog table owns a media entry.
type Resource string

// Parent resource kinds stored on media.resource_type.
const (
	// ResourceBoardgame is the parent resource for boardgame images.
	ResourceBoardgame Resource = "boardgame"
	// ResourceCategory is the parent resource for category images.
	ResourceCategory Resource = "category"
	// ResourceMechanism is the parent resource for mechanism images.
	ResourceMechanism Resource = "mechanism"
	// ResourceContributor is the parent resource for contributor images.
	ResourceContributor Resource = "contributor"
)

// Valid reports whether r is a supported parent kind.
func (r Resource) Valid() bool {
	switch r {
	case ResourceBoardgame, ResourceCategory, ResourceMechanism, ResourceContributor:
		return true
	default:
		return false
	}
}

// ContentType is a MIME type allowed for official image slots.
type ContentType string

const (
	// ContentTypeJPEG is the MIME type for JPEG images.
	ContentTypeJPEG ContentType = "image/jpeg"
	// ContentTypePNG is the MIME type for PNG images.
	ContentTypePNG ContentType = "image/png"
	// ContentTypeWebP is the MIME type for WebP images.
	ContentTypeWebP ContentType = "image/webp"
)

// Valid reports whether c is a supported image MIME type.
func (c ContentType) Valid() bool {
	switch c {
	case ContentTypeJPEG, ContentTypePNG, ContentTypeWebP:
		return true
	default:
		return false
	}
}

// parseContentType maps an HTTP or object-store Content-Type header onto ContentType.
func parseContentType(raw string) ContentType {
	return ContentType(strings.ToLower(strings.TrimSpace(raw)))
}

const (
	// MaxSize is the complete Head size cap. A client can still PUT a larger object to the presigned URL;
	// Complete refuses to register it after Head, so it never becomes a thumbnail or cover in the database.
	// Rejected objects cost storage until cleanup. Restricting at presign would avoid that but would trust a client-declared size, which is easier to falsify than the bytes storage reports.
	MaxSize = 5 << 20
)

// buildKey is Catalog's storage path. The client file name is not used.
func buildKey(resource Resource, slug string, typ Type) string {
	return string(resource) + "/" + slug + "/" + string(typ)
}
