-- Catalog media references. Actual media bytes live in a separate storage

CREATE TABLE media (
    key           VARCHAR(512) NOT NULL,
    type          VARCHAR(32) NOT NULL,
    resource_type VARCHAR(32) NOT NULL,
    resource_id   INTEGER NOT NULL,
    url           TEXT NOT NULL,
    content_type  VARCHAR(64) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (key, type)
);

CREATE UNIQUE INDEX media_resource_slot_unique
    ON media (resource_type, resource_id, type)
    WHERE type IN ('thumbnail', 'cover');

CREATE INDEX media_resource_idx ON media (resource_type, resource_id);

CREATE TRIGGER media_updated_at
    BEFORE UPDATE ON media
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
