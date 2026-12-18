package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store/postgres/sql"
)

// UpsertMedia inserts or replaces a media row.
func (p *Postgres) UpsertMedia(ctx context.Context, rec media.Record) error {
	_, err := p.pool.Exec(ctx, sql.UpsertMedia,
		rec.Key, string(rec.Type), string(rec.Resource), rec.ResourceID, rec.URL, string(rec.ContentType),
	)
	return mapPgError(ctx, err)
}

// GetMedia retrieves one slot for a parent resource.
func (p *Postgres) GetMedia(ctx context.Context, resource media.Resource, id uint, typ media.Type) (media.Record, error) {
	rows, err := p.pool.Query(ctx, sql.SelectMediaSlot, string(resource), id, string(typ))
	if err != nil {
		return media.Record{}, mapPgError(ctx, err)
	}
	rec, err := pgx.CollectOneRow(rows, scanMediaRow)
	return rec, mapPgError(ctx, err)
}

// DeleteMedia removes one slot and returns the deleted row.
func (p *Postgres) DeleteMedia(ctx context.Context, resource media.Resource, id uint, typ media.Type) (media.Record, error) {
	rows, err := p.pool.Query(ctx, sql.DeleteMediaSlot, string(resource), id, string(typ))
	if err != nil {
		return media.Record{}, mapPgError(ctx, err)
	}
	rec, err := pgx.CollectOneRow(rows, scanMediaRow)
	return rec, mapPgError(ctx, err)
}

// ListMedia retrieves media rows for many parents of one kind.
func (p *Postgres) ListMedia(ctx context.Context, resource media.Resource, ids []uint) ([]media.Record, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := p.pool.Query(ctx, sql.SelectMediaByResources, string(resource), toInt32(ids))
	if err != nil {
		return nil, mapPgError(ctx, err)
	}
	records, err := pgx.CollectRows(rows, scanMediaRow)
	return records, mapPgError(ctx, err)
}

// DeleteMediaForResources removes every media row for the given parents.
func (p *Postgres) DeleteMediaForResources(ctx context.Context, resource media.Resource, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := p.pool.Exec(ctx, sql.DeleteMediaForResources, string(resource), toInt32(ids))
	return mapPgError(ctx, err)
}

func (p *Postgres) mediaForResources(
	ctx context.Context,
	resource media.Resource,
	ids []uint,
	types ...media.Type,
) ([]media.Record, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	records, err := p.ListMedia(ctx, resource, ids)
	if err != nil {
		return nil, err
	}
	if len(types) == 0 {
		return records, nil
	}
	wanted := make(map[media.Type]struct{}, len(types))
	for _, typ := range types {
		wanted[typ] = struct{}{}
	}
	out := make([]media.Record, 0, len(records))
	for _, rec := range records {
		if _, ok := wanted[rec.Type]; ok {
			out = append(out, rec)
		}
	}
	return out, nil
}

func scanMediaRow(row pgx.CollectableRow) (media.Record, error) {
	var rec media.Record
	var typ, resource string
	err := row.Scan(
		&rec.Key, &typ, &resource, &rec.ResourceID, &rec.URL, &rec.ContentType, &rec.CreatedAt, &rec.UpdatedAt,
	)
	rec.Type = media.Type(typ)
	rec.Resource = media.Resource(resource)
	return rec, err
}

// toInt32 converts resource IDs from uint to int32. PostgreSQL int4 arrays require int32, and pgx maps uint to numeric rather than int4.
func toInt32(ids []uint) []int32 {
	out := make([]int32, len(ids))
	for i, id := range ids {
		out[i] = int32(id)
	}
	return out
}

// assignSlot writes an optional thumbnail or cover onto a resource field.
// The fields are nilable *media.Slot values, so the helper takes **media.Slot to replace a nil field with a new slot, not only mutate an existing one.
func assignSlot(thumbnail **media.Slot, cover **media.Slot, typ media.Type, slot media.Slot) {
	copySlot := slot
	switch typ {
	case media.TypeThumbnail:
		*thumbnail = &copySlot
	case media.TypeCover:
		*cover = &copySlot
	}
}
