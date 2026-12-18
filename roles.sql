\set ON_ERROR_STOP on
\getenv apppw APP_DB_PASSWORD
\getenv aipw AI_DB_PASSWORD
BEGIN;
SELECT 'CREATE ROLE ops_app LOGIN' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='ops_app') \gexec
SELECT 'CREATE ROLE ops_ai LOGIN' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='ops_ai') \gexec
ALTER ROLE ops_app PASSWORD :'apppw';
ALTER ROLE ops_ai PASSWORD :'aipw';
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT SELECT,INSERT,UPDATE ON tickets,rules,outbox,schedules TO ops_app;
GRANT SELECT,INSERT ON events TO ops_app;
GRANT SELECT,INSERT,DELETE ON sessions TO ops_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO ops_app;
GRANT SELECT ON handbook TO ops_ai;
COMMIT;
