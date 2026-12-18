package postgres

import (
	"context"

	"github.com/FranciscoBarao/catalog/internal/store/postgres/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/FranciscoBarao/catalog/internal/category"
	"github.com/FranciscoBarao/catalog/internal/listopt"
	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store"
)

// CreateCategory inserts a new category into the database.
func (p *Postgres) CreateCategory(ctx context.Context, c *category.Category) error {
	err := p.pool.QueryRow(ctx, sql.InsertCategory, c.Slug, c.Name, c.BggID).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	return mapPgError(ctx, err)
}

// GetCategoryBySlug retrieves a single category by slug.
func (p *Postgres) GetCategoryBySlug(ctx context.Context, slug string) (category.Category, error) {
	rows, err := p.pool.Query(ctx, sql.SelectCategoryBySlug, slug)
	if err != nil {
		return category.Category{}, mapPgError(ctx, err)
	}
	c, err := pgx.CollectOneRow(rows, scanCategoryRow)
	if err != nil {
		return category.Category{}, mapPgError(ctx, err)
	}
	if err := p.attachCategoryMedia(ctx, []*category.Category{&c}, media.TypeThumbnail, media.TypeCover); err != nil {
		return category.Category{}, err
	}
	return c, nil
}

// GetCategoryIDBySlug retrieves only the id of an active category by slug.
func (p *Postgres) GetCategoryIDBySlug(ctx context.Context, slug string) (uint, error) {
	var id uint
	err := p.pool.QueryRow(ctx, sql.SelectCategoryIDBySlug, slug).Scan(&id)
	return id, mapPgError(ctx, err)
}

// GetAllCategories retrieves active categories with optional filtering, sorting,
// and pagination, returning the page and the total count of matching rows.
func (p *Postgres) GetAllCategories(ctx context.Context, query listopt.Query) ([]category.Category, int, error) {
	countQuery, countArgs := buildCountQuery(sql.CountCategories, query)
	selectQuery, selectArgs := buildPaginatedQuery(sql.SelectAllCategories, query)

	var total int
	if err := p.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, mapPgError(ctx, err)
	}

	rows, err := p.pool.Query(ctx, selectQuery, selectArgs...)
	if err != nil {
		return nil, 0, mapPgError(ctx, err)
	}
	categories, err := pgx.CollectRows(rows, scanCategoryRow)
	if err != nil {
		return nil, 0, mapPgError(ctx, err)
	}
	ptrs := make([]*category.Category, len(categories))
	for i := range categories {
		ptrs[i] = &categories[i]
	}
	if err := p.attachCategoryMedia(ctx, ptrs, media.TypeThumbnail); err != nil {
		return nil, 0, err
	}
	return categories, total, nil
}

// DeleteCategory soft-deletes or hard-deletes a category by slug.
func (p *Postgres) DeleteCategory(ctx context.Context, slug string, hard bool) error {
	var (
		cmd pgconn.CommandTag
		err error
	)
	if hard {
		return p.hardDeleteWithMedia(ctx, sql.DeleteMediaForCategorySlug, sql.HardDeleteCategory, slug)
	}
	cmd, err = p.pool.Exec(ctx, sql.SoftDeleteCategory, slug)
	if err != nil {
		return mapPgError(ctx, err)
	}
	if cmd.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (p *Postgres) attachCategoryMedia(ctx context.Context, items []*category.Category, types ...media.Type) error {
	ids := make([]uint, len(items))
	byID := make(map[uint]*category.Category, len(items))
	for i, item := range items {
		ids[i] = item.ID
		byID[item.ID] = item
	}
	records, err := p.mediaForResources(ctx, media.ResourceCategory, ids, types...)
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

func (p *Postgres) hardDeleteWithMedia(ctx context.Context, mediaSQL string, deleteSQL string, slug string) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return mapPgError(ctx, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, mediaSQL, slug); err != nil {
		return mapPgError(ctx, err)
	}
	cmd, err := tx.Exec(ctx, deleteSQL, slug)
	if err != nil {
		return mapPgError(ctx, err)
	}
	if cmd.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return mapPgError(ctx, tx.Commit(ctx))
}

func scanCategoryRow(row pgx.CollectableRow) (category.Category, error) {
	var c category.Category
	err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.BggID, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
	return c, err
}
