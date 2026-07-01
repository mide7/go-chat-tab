-- Custom SQL migration file, put your code below! --
DROP FUNCTION IF EXISTS immutable_concat_ws(text, text []);
CREATE OR REPLACE FUNCTION immutable_concat_ws(sep text, VARIADIC arr anyarray) RETURNS text LANGUAGE sql IMMUTABLE AS $$
SELECT concat_ws(sep, VARIADIC arr::text []);
$$;