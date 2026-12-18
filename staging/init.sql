CREATE ROLE ops_app LOGIN PASSWORD 'fixture-local-app';
CREATE ROLE ops_ai LOGIN PASSWORD 'fixture-local-ai';
REVOKE CREATE ON SCHEMA public FROM PUBLIC;


CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
