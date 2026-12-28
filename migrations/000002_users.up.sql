CREATE TABLE users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- NULL разрешён из-за ссылок, созданных на первом этапе
ALTER TABLE links ADD COLUMN user_id BIGINT REFERENCES users(id);
CREATE INDEX links_user_id_idx ON links (user_id);