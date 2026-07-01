DROP INDEX IF EXISTS users_search_trgm_index_v1;
CREATE INDEX IF NOT EXISTS users_search_index_v1 ON users USING gin (
    immutable_concat_ws(' ', "email"::text, "username"::text) gin_trgm_ops
);
-- Breakpoint --
CREATE INDEX IF NOT EXISTS profile_search_index_v1 ON profiles USING gin (
    immutable_concat_ws(' ', "first_name"::text, "last_name"::text) gin_trgm_ops
);
-- Breakpoint --