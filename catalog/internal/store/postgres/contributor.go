package postgres

import (
	"context"

	"github.com/FranciscoBarao/catalog/internal/store/postgres/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/FranciscoBarao/catalog/internal/contributor"
	"github.com/FranciscoBarao/catalog/internal/listopt"
	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store"
)

// CreateContributor inserts a new contributor.
func (p *Postgres) CreateContributor(ctx context.Context, c *contributor.Contributor) error {
	err := p.pool.QueryRow(ctx, sql.InsertContributor, c.Slug, c.Name, c.Bio, c.BggID).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	return mapPgError(ctx, err)
}

// UpdateContributor updates contributor fields by slug and refreshes updated_at.
func (p *Postgres) UpdateContributor(ctx context.Context, c *contributor.Contributor) error {
	err := p.pool.QueryRow(ctx, sql.UpdateContributor, c.Name, c.Bio, c.BggID, c.Slug).
		Scan(&c.UpdatedAt)
	return mapPgError(ctx, err)
}

// GetContributorBySlug retrieves a contributor by slug.
func (p *Postgres) GetContributorBySlug(ctx context.Context, slug string) (contributor.Contributor, error) {
	rows, err := p.pool.Query(ctx, sql.SelectContributorBySlug, slug)
	if err != nil {
		return contributor.Contributor{}, mapPgError(ctx, err)
	}
	c, err := pgx.CollectOneRow(rows, scanContributorRow)
	if err != nil {
		return contributor.Contributor{}, mapPgError(ctx, err)
	}
	if err := p.attachContributorMedia(ctx, []*contributor.Contributor{&c}, media.TypeThumbnail, media.TypeCover); err != nil {
		return contributor.Contributor{}, err
	}
	return c, nil
}

// GetContributorIDBySlug retrieves only the id of an active contributor by slug.
func (p *Postgres) GetContributorIDBySlug(ctx context.Context, slug string) (uint, error) {
	var id uint
	err := p.pool.QueryRow(ctx, sql.SelectContributorIDBySlug, slug).Scan(&id)
	return id, mapPgError(ctx, err)
}

// GetAllContributors retrieves active contributors with optional filtering,
// sorting, and pagination, returning the page and the total count of matching rows.
func (p *Postgres) GetAllContributors(ctx context.Context, query listopt.Query) ([]contributor.Contributor, int, error) {
	countQuery, countArgs := buildCountQuery(sql.CountContributors, query)
	selectQuery, selectArgs := buildPaginatedQuery(sql.SelectAllContributors, query)

	var total int
	if err := p.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, mapPgError(ctx, err)
	}

	rows, err := p.pool.Query(ctx, selectQuery, selectArgs...)
	if err != nil {
		return nil, 0, mapPgError(ctx, err)
	}
	contributors, err := pgx.CollectRows(rows, scanContributorRow)
	if err != nil {
		return nil, 0, mapPgError(ctx, err)
	}
	ptrs := make([]*contributor.Contributor, len(contributors))
	for i := range contributors {
		ptrs[i] = &contributors[i]
	}
	if err := p.attachContributorMedia(ctx, ptrs, media.TypeThumbnail); err != nil {
		return nil, 0, err
	}
	return contributors, total, nil
}

// DeleteContributor soft-deletes or hard-deletes a contributor.
func (p *Postgres) DeleteContributor(ctx context.Context, slug string, hard bool) error {
	var (
		cmd pgconn.CommandTag
		err error
	)
	if hard {
		return p.hardDeleteWithMedia(ctx, sql.DeleteMediaForContributorSlug, sql.HardDeleteContributor, slug)
	}
	cmd, err = p.pool.Exec(ctx, sql.SoftDeleteContributor, slug)
	if err != nil {
		return mapPgError(ctx, err)
	}
	if cmd.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (p *Postgres) attachContributorMedia(ctx context.Context, items []*contributor.Contributor, types ...media.Type) error {
	ids := make([]uint, len(items))
	byID := make(map[uint]*contributor.Contributor, len(items))
	for i, item := range items {
		ids[i] = item.ID
		byID[item.ID] = item
	}
	records, err := p.mediaForResources(ctx, media.ResourceContributor, ids, types...)
	if err != nil {
		return err
	}
	for _, rec := range records {
		item := byID[rec.ResourceID]
		if item == nil {
			continue
		}
		assignSlot(&item.Thumbnail, &item.Cover, rec.Type, rec.Slot())
	}
	return nil
}

func scanContributorRow(row pgx.CollectableRow) (contributor.Contributor, error) {
	var c contributor.Contributor
	err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.Bio, &c.BggID, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
	return c, err
}
