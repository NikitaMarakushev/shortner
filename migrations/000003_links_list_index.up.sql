CREATE INDEX links_user_id_id_idx ON links (user_id, id DESC);
DROP INDEX links_user_id_idx;
