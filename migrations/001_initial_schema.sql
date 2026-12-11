-- MangaStream — Initial Schema
-- Applied automatically at startup by store.Migrate().
-- Never edit applied migrations; add a new file instead.

-- ── Extensions ───────────────────────────────────────────────────────────────
CREATE EXTENSION IF NOT EXISTS "pgcrypto";  -- gen_random_uuid(), crypt()

-- ── Enum types ────────────────────────────────────────────────────────────────
CREATE TYPE user_role    AS ENUM ('reader', 'translator', 'publisher', 'admin');
CREATE TYPE user_status  AS ENUM ('active', 'suspended', 'banned', 'pending_verify');
CREATE TYPE manga_status AS ENUM ('ongoing', 'completed', 'hiatus', 'cancelled');
CREATE TYPE content_rating AS ENUM ('all_ages', 'teen', 'mature', 'explicit');

-- ── Users ─────────────────────────────────────────────────────────────────────
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username        TEXT NOT NULL,
    email           TEXT NOT NULL,
    password_hash   TEXT NOT NULL,
    role            user_role   NOT NULL DEFAULT 'reader',
    status          user_status NOT NULL DEFAULT 'pending_verify',
    email_verified  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at   TIMESTAMPTZ,

    CONSTRAINT users_username_key UNIQUE (username),
    CONSTRAINT users_email_key    UNIQUE (email)
);

CREATE INDEX idx_users_email    ON users(email);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_status   ON users(status);

-- ── Sessions ──────────────────────────────────────────────────────────────────
-- DB-backed sessions allow instant revocation (ban, force-logout, etc.)
CREATE TABLE sessions (
    id             TEXT PRIMARY KEY,          -- 64-char hex (32 random bytes)
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf_token     TEXT NOT NULL,             -- 64-char hex, per-session
    ip_address     INET,
    user_agent     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at     TIMESTAMPTZ NOT NULL,
    last_active_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_user_id    ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);  -- for cleanup queries

-- ── Email verification tokens ─────────────────────────────────────────────────
CREATE TABLE email_verifications (
    token      TEXT PRIMARY KEY,              -- 64-char hex
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '24 hours'
);

-- ── Password reset tokens ─────────────────────────────────────────────────────
CREATE TABLE password_resets (
    token      TEXT PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '1 hour',
    used_at    TIMESTAMPTZ                   -- set on use; checked before allowing reset
);

-- ── Manga ─────────────────────────────────────────────────────────────────────
CREATE TABLE manga (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug              TEXT NOT NULL,
    title             TEXT NOT NULL,
    alternative_titles TEXT[],
    description       TEXT,
    cover_image_url   TEXT,
    status            manga_status   NOT NULL DEFAULT 'ongoing',
    rating            content_rating NOT NULL DEFAULT 'all_ages',
    avg_rating        NUMERIC(3,1),
    author            TEXT,
    artist            TEXT,
    published_at      DATE,
    publisher_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    is_published      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT manga_slug_key UNIQUE (slug)
);

CREATE INDEX idx_manga_slug        ON manga(slug);
CREATE INDEX idx_manga_publisher   ON manga(publisher_id);
CREATE INDEX idx_manga_is_published ON manga(is_published) WHERE is_published;

-- ── Genres ────────────────────────────────────────────────────────────────────
CREATE TABLE genres (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE
);

CREATE TABLE manga_genres (
    manga_id  UUID    NOT NULL REFERENCES manga(id)   ON DELETE CASCADE,
    genre_id  INTEGER NOT NULL REFERENCES genres(id)  ON DELETE CASCADE,
    PRIMARY KEY (manga_id, genre_id)
);

-- ── Chapters & Translations ───────────────────────────────────────────────────
CREATE TABLE chapters (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    manga_id       UUID NOT NULL REFERENCES manga(id) ON DELETE CASCADE,
    chapter_number NUMERIC(6,1) NOT NULL,     -- supports .5 chapters
    title          TEXT,
    language       CHAR(5) NOT NULL DEFAULT 'en',
    translator_id  UUID REFERENCES users(id) ON DELETE SET NULL,
    trans_type     TEXT NOT NULL DEFAULT 'fan'  CHECK (trans_type IN ('official','fan')),
    trans_label    TEXT NOT NULL,
    trans_author   TEXT NOT NULL,
    is_published   BOOLEAN NOT NULL DEFAULT FALSE,
    published_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chapters_unique_trans UNIQUE (manga_id, chapter_number, language, trans_type, trans_label)
);

CREATE INDEX idx_chapters_manga    ON chapters(manga_id);
CREATE INDEX idx_chapters_published ON chapters(is_published) WHERE is_published;

CREATE TABLE pages (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chapter_id  UUID NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
    page_number INTEGER NOT NULL,
    image_url   TEXT NOT NULL,

    CONSTRAINT pages_unique_number UNIQUE (chapter_id, page_number)
);

CREATE INDEX idx_pages_chapter ON pages(chapter_id);

-- ── Reading progress ──────────────────────────────────────────────────────────
CREATE TABLE reading_progress (
    user_id    UUID NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    chapter_id UUID NOT NULL REFERENCES chapters(id) ON DELETE CASCADE,
    last_page  INTEGER NOT NULL DEFAULT 1,
    completed  BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, chapter_id)
);

-- ── Bookmarks ─────────────────────────────────────────────────────────────────
CREATE TABLE bookmarks (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    manga_id   UUID NOT NULL REFERENCES manga(id)  ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, manga_id)
);

-- ── User preferences (JSONB — add fields without migrations) ──────────────────
CREATE TABLE user_preferences (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    preferences JSONB NOT NULL DEFAULT '{}',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── Audit log (append-only; admin actions must be recorded before returning) ──
CREATE TABLE audit_log (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    action      TEXT NOT NULL,
    target_type TEXT,
    target_id   TEXT,
    metadata    JSONB,
    ip_address  INET,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_actor   ON audit_log(actor_id);
CREATE INDEX idx_audit_created ON audit_log(created_at DESC);
CREATE INDEX idx_audit_action  ON audit_log(action);
