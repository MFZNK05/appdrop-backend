-- Create pages table
CREATE TABLE IF NOT EXISTS pages (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL,
    route      TEXT NOT NULL,
    is_home    BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Only one page can be home
CREATE UNIQUE INDEX IF NOT EXISTS idx_pages_single_home
    ON pages (is_home) WHERE is_home = true;

-- Route must be unique
CREATE UNIQUE INDEX IF NOT EXISTS idx_pages_route
    ON pages (route);

-- Create widgets table
CREATE TABLE IF NOT EXISTS widgets (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    page_id    UUID NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    type       TEXT NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0,
    config     JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index for fast widget lookups by page
CREATE INDEX IF NOT EXISTS idx_widgets_page_position
    ON widgets (page_id, position);
