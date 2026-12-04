
CREATE TABLE assets (
    id UUID PRIMARY KEY,
    owner_id UUID NOT NULL,
    content_hash VARCHAR(64) NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT chk_assets_content_hash
        CHECK (content_hash ~ '^[0-9a-f]{64}$'),

    CONSTRAINT chk_assets_title
        CHECK (length(btrim(title)) > 0),

    CONSTRAINT chk_assets_status
        CHECK (status IN ('draft', 'registered', 'archived')),

    CONSTRAINT chk_assets_timestamps
        CHECK (updated_at >= created_at)
);

CREATE INDEX idx_assets_owner_id
    ON assets(owner_id);

CREATE INDEX idx_assets_owner_created_at
    ON assets(owner_id, created_at DESC);

