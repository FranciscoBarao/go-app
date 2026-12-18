package sql

// UpsertMedia inserts or replaces a media row keyed by (key, type).
const UpsertMedia = `INSERT INTO media (key, type, resource_type, resource_id, url, content_type)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (key, type) DO UPDATE SET
    resource_type = EXCLUDED.resource_type,
    resource_id = EXCLUDED.resource_id,
    url = EXCLUDED.url,
    content_type = EXCLUDED.content_type,
    updated_at = NOW()`

// SelectMediaSlot retrieves one slot for a parent resource.
const SelectMediaSlot = `SELECT key, type, resource_type, resource_id, url, content_type, created_at, updated_at
FROM media
WHERE resource_type = $1 AND resource_id = $2 AND type = $3`

// SelectMediaByResources retrieves media rows for many parents of one kind.
const SelectMediaByResources = `SELECT key, type, resource_type, resource_id, url, content_type, created_at, updated_at
FROM media
WHERE resource_type = $1 AND resource_id = ANY($2)`

// DeleteMediaSlot removes one slot and returns the deleted row.
const DeleteMediaSlot = `DELETE FROM media
WHERE resource_type = $1 AND resource_id = $2 AND type = $3
RETURNING key, type, resource_type, resource_id, url, content_type, created_at, updated_at`

// DeleteMediaForResources removes every media row for the given parents.
const DeleteMediaForResources = `DELETE FROM media
WHERE resource_type = $1 AND resource_id = ANY($2)`

// DeleteMediaForBoardgameTree removes media for a boardgame and its expansions.
const DeleteMediaForBoardgameTree = `DELETE FROM media
WHERE resource_type = 'boardgame'
  AND resource_id IN (SELECT id FROM boardgames WHERE id = $1 OR boardgame_id = $1)`

// DeleteMediaForCategorySlug removes media for the category with this slug.
const DeleteMediaForCategorySlug = `DELETE FROM media
WHERE resource_type = 'category'
  AND resource_id IN (SELECT id FROM categories WHERE slug = $1)`

// DeleteMediaForMechanismSlug removes media for the mechanism with this slug.
const DeleteMediaForMechanismSlug = `DELETE FROM media
WHERE resource_type = 'mechanism'
  AND resource_id IN (SELECT id FROM mechanisms WHERE slug = $1)`

// DeleteMediaForContributorSlug removes media for the contributor with this slug.
const DeleteMediaForContributorSlug = `DELETE FROM media
WHERE resource_type = 'contributor'
  AND resource_id IN (SELECT id FROM contributors WHERE slug = $1)`
