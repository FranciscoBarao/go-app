package contributor

import (
	"context"
	"errors"
	"fmt"

	"github.com/FranciscoBarao/catalog/internal/media"
)

// MediaService coordinates media rows and object storage for contributor slots.
type MediaService interface {
	Presign(ctx context.Context, resource media.Resource, id uint, slug string, typ media.Type, contentType string) (media.Upload, error)
	Complete(ctx context.Context, resource media.Resource, id uint, slug string, typ media.Type, contentType string) (media.Slot, error)
	Delete(ctx context.Context, resource media.Resource, id uint, typ media.Type) error
	ListByResource(ctx context.Context, resource media.Resource, ids []uint) ([]media.Record, error)
	DeleteBatchFromStore(ctx context.Context, records []media.Record)
}

// PresignImage returns a PUT URL for a contributor image slot.
func (svc *Service) PresignImage(ctx context.Context, slugStr string, typ media.Type, contentType string) (media.Upload, error) {
	c, err := svc.Get(ctx, slugStr)
	if err != nil {
		return media.Upload{}, err
	}
	upload, err := svc.images.Presign(ctx, media.ResourceContributor, c.ID, c.Slug, typ, contentType)
	switch {
	case err == nil:
		return upload, nil
	case errors.Is(err, media.ErrNotFound):
		return upload, fmt.Errorf("%s: %w", err.Error(), ErrNotFound)
	case errors.Is(err, media.ErrValidation):
		return upload, fmt.Errorf("%s: %w", err.Error(), ErrValidation)
	default:
		return upload, err
	}
}

// CompleteImage heads the uploaded object and persists the slot.
func (svc *Service) CompleteImage(ctx context.Context, slugStr string, typ media.Type, contentType string) (media.Slot, error) {
	c, err := svc.Get(ctx, slugStr)
	if err != nil {
		return media.Slot{}, err
	}
	slot, err := svc.images.Complete(ctx, media.ResourceContributor, c.ID, c.Slug, typ, contentType)
	switch {
	case err == nil:
		return slot, nil
	case errors.Is(err, media.ErrNotFound):
		return slot, fmt.Errorf("%s: %w", err.Error(), ErrNotFound)
	case errors.Is(err, media.ErrValidation):
		return slot, fmt.Errorf("%s: %w", err.Error(), ErrValidation)
	default:
		return slot, err
	}
}

// DeleteImage removes a contributor image slot.
func (svc *Service) DeleteImage(ctx context.Context, slugStr string, typ media.Type) error {
	c, err := svc.Get(ctx, slugStr)
	if err != nil {
		return err
	}
	err = svc.images.Delete(ctx, media.ResourceContributor, c.ID, typ)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, media.ErrNotFound):
		return fmt.Errorf("%s: %w", err.Error(), ErrNotFound)
	case errors.Is(err, media.ErrValidation):
		return fmt.Errorf("%s: %w", err.Error(), ErrValidation)
	default:
		return err
	}
}
