
GRANT SELECT,INSERT,UPDATE ON tickets,rules,outbox,schedules TO ops_app;
GRANT SELECT,INSERT ON events TO ops_app;
GRANT SELECT,INSERT,DELETE ON sessions TO ops_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO ops_app;
GRANT SELECT ON handbook TO ops_ai;


