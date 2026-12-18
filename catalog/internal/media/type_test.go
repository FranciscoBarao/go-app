package media

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTypeValid(t *testing.T) {
	tests := []struct {
		name string
		typ  Type
		want bool
	}{
		{name: "thumbnail", typ: TypeThumbnail, want: true},
		{name: "cover", typ: TypeCover, want: true},
		{name: "gallery", typ: Type("gallery"), want: false},
		{name: "empty", typ: Type(""), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.typ.Valid())
		})
	}
}

func TestResourceValid(t *testing.T) {
	tests := []struct {
		name     string
		resource Resource
		want     bool
	}{
		{name: "boardgame", resource: ResourceBoardgame, want: true},
		{name: "category", resource: ResourceCategory, want: true},
		{name: "mechanism", resource: ResourceMechanism, want: true},
		{name: "contributor", resource: ResourceContributor, want: true},
		{name: "unknown", resource: Resource("user"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.resource.Valid())
		})
	}
}

func TestContentTypeValid(t *testing.T) {
	tests := []struct {
		name string
		typ  ContentType
		want bool
	}{
		{name: "jpeg", typ: ContentTypeJPEG, want: true},
		{name: "png", typ: ContentTypePNG, want: true},
		{name: "webp", typ: ContentTypeWebP, want: true},
		{name: "uppercase", typ: parseContentType("IMAGE/WEBP"), want: true},
		{name: "padded", typ: parseContentType(" image/png "), want: true},
		{name: "svg", typ: ContentType("image/svg+xml"), want: false},
		{name: "html", typ: ContentType("text/html"), want: false},
		{name: "empty", typ: ContentType(""), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.typ.Valid())
		})
	}
}

func TestBuildKey(t *testing.T) {
	assert.Equal(t, "boardgame/catan/thumbnail", buildKey(ResourceBoardgame, "catan", TypeThumbnail))
	assert.Equal(t, "category/economic/cover", buildKey(ResourceCategory, "economic", TypeCover))
}
