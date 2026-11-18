-- Migration 000040: Blog Posts (minimal real CMS backing the admin "Blog & Content" settings page)

CREATE TABLE IF NOT EXISTS blog_posts (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            VARCHAR(200) NOT NULL,
    slug             VARCHAR(220) UNIQUE NOT NULL,
    excerpt          TEXT,
    content          TEXT NOT NULL,
    cover_image_url  VARCHAR(500),
    author_name      VARCHAR(120),
    status           VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    is_featured      BOOLEAN NOT NULL DEFAULT false,
    meta_title       VARCHAR(200),
    meta_description VARCHAR(300),
    published_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_blog_posts_slug ON blog_posts (slug);
CREATE INDEX IF NOT EXISTS idx_blog_posts_status ON blog_posts (status, published_at DESC);
