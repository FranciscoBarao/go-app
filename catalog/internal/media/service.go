package media

import (
	"context"
	"errors"
	"fmt"

	"github.com/FranciscoBarao/catalog/internal/logging"
	"github.com/FranciscoBarao/catalog/internal/store"
)

//go:generate mockgen -package media -destination service_mock.go . Database,Store

// Errors returned by the image service. Resource services wrap them with their own sentinels.
var (
	// ErrNotFound is returned when a record is not found.
	ErrNotFound = errors.New("record not found")
	// ErrValidation is returned when a record is not valid.
	ErrValidation = errors.New("validation failed")
)

// Database persists media rows.
type Database interface {
	UpsertMedia(ctx context.Context, rec Record) error
	GetMedia(ctx context.Context, resource Resource, id uint, typ Type) (Record, error)
	DeleteMedia(ctx context.Context, resource Resource, id uint, typ Type) (Record, error)
	ListMedia(ctx context.Context, resource Resource, ids []uint) ([]Record, error)
	DeleteMediaForResources(ctx context.Context, resource Resource, ids []uint) error
}

// Store is the S3-compatible byte store.
type Store interface {
	Presign(ctx context.Context, key string, contentType string) (Upload, error)
	Head(ctx context.Context, key string) (ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	PublicURL(key string) string
	IsPublicURL(rawURL string) bool
}

// Service coordinates media rows and object storage.
type Service struct {
	db         Database
	mediaStore Store
}

// NewService creates an image Service.
func NewService(db Database, mediaStore Store) *Service {
	return &Service{db: db, mediaStore: mediaStore}
}

// Presign returns a PUT URL for a slot on an existing resource.
func (svc *Service) Presign(
	ctx context.Context,
	resource Resource,
	id uint,
	slug string,
	typ Type,
	contentType string,
) (Upload, error) {
	ct := parseContentType(contentType)
	if err := validateSlot(resource, typ, ct); err != nil {
		return Upload{}, err
	}
	key := buildKey(resource, slug, typ)
	upload, err := svc.mediaStore.Presign(ctx, key, string(ct))
	if err != nil {
		return Upload{}, fmt.Errorf("presign %s %q %s: internal error", resource, slug, typ)
	}
	return upload, nil
}

// Complete Heads the object and upserts the media row.
func (svc *Service) Complete(
	ctx context.Context,
	resource Resource,
	id uint,
	slug string,
	typ Type,
	contentType string,
) (Slot, error) {
	ct := parseContentType(contentType)
	if err := validateSlot(resource, typ, ct); err != nil {
		return Slot{}, err
	}
	key := buildKey(resource, slug, typ)
	info, err := svc.mediaStore.Head(ctx, key)
	headType, err := validateHead(key, info, err, ct)
	if err != nil {
		return Slot{}, err
	}
	rec := Record{
		Key:         key,
		Type:        typ,
		Resource:    resource,
		ResourceID:  id,
		URL:         svc.mediaStore.PublicURL(key),
		ContentType: headType,
	}
	if err := svc.db.UpsertMedia(ctx, rec); err != nil {
		return Slot{}, fmt.Errorf("complete image %q: internal error", key)
	}
	return rec.Slot(), nil
}

// Delete removes the media row then best-effort deletes stored bytes.
func (svc *Service) Delete(ctx context.Context, resource Resource, id uint, typ Type) error {
	if !resource.Valid() || !typ.Valid() {
		return fmt.Errorf("image type %q: %w", typ, ErrValidation)
	}
	rec, err := svc.db.DeleteMedia(ctx, resource, id, typ)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil
	case err != nil:
		return fmt.Errorf("delete image %s %d %s: internal error", resource, id, typ)
	}
	svc.deleteStored(ctx, rec)
	return nil
}

// ListByResource returns media rows for ids of one kind.
func (svc *Service) ListByResource(ctx context.Context, resource Resource, ids []uint) ([]Record, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	records, err := svc.db.ListMedia(ctx, resource, ids)
	if err != nil {
		return nil, fmt.Errorf("list media %s: internal error", resource)
	}
	return records, nil
}

// DeleteBatchFromStore best-effort deletes bucket objects for records whose URL is ours.
func (svc *Service) DeleteBatchFromStore(ctx context.Context, records []Record) {
	for _, rec := range records {
		svc.deleteStored(ctx, rec)
	}
}

// deleteStored best-effort deletes a MinIO object for a media row, skipping an empty key or a URL
// outside Catalog's public media base and logging failures instead of returning them.
func (svc *Service) deleteStored(ctx context.Context, rec Record) {
	if rec.Key == "" || !svc.mediaStore.IsPublicURL(rec.URL) {
		return
	}
	if err := svc.mediaStore.Delete(ctx, rec.Key); err != nil {
		logging.FromCtx(ctx).Error().Str("key", rec.Key).Msg("media object delete failed")
	}
}

// validateHead validates Head information and returns the content type for the record.
func validateHead(key string, info ObjectInfo, err error, ct ContentType) (ContentType, error) {
	switch {
	case err == nil:
	case errors.Is(err, store.ErrNotFound):
		return "", fmt.Errorf("image object %q: %w", key, ErrNotFound)
	default:
		return "", fmt.Errorf("head image %q: internal error", key)
	}
	if info.Size <= 0 || info.Size > MaxSize {
		return "", fmt.Errorf("image object %q size %d: %w", key, info.Size, ErrValidation)
	}
	headType := ct
	if info.ContentType != "" {
		headType = parseContentType(info.ContentType)
	}
	if !headType.Valid() {
		return "", fmt.Errorf("image object %q content type %q: %w", key, headType, ErrValidation)
	}
	return headType, nil
}

// validateSlot validates the resource type, media type, and content type for a given slot.
func validateSlot(resource Resource, typ Type, contentType ContentType) error {
	if !resource.Valid() {
		return fmt.Errorf("resource type %q: %w", resource, ErrValidation)
	}
	if !typ.Valid() {
		return fmt.Errorf("image type %q: %w", typ, ErrValidation)
	}
	if !contentType.Valid() {
		return fmt.Errorf("content type %q: %w", contentType, ErrValidation)
	}
	return nil
}
