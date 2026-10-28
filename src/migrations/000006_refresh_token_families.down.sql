-- refresh_tokens is dropped in 000007 down, which golang-migrate runs first.
DROP TABLE IF EXISTS refresh_token_families;
