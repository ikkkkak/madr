-- Run once as a superuser (postgres) when the API user gets SQLSTATE 42501.
-- Example: psql -U postgres -d maisonadrardb -f scripts/fix-maisonadrar-permissions.sql

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maisonadrar') THEN
    RAISE NOTICE 'Role maisonadrar does not exist — create it first.';
    RETURN;
  END IF;

  GRANT CONNECT ON DATABASE maisonadrardb TO maisonadrar;
  GRANT USAGE ON SCHEMA public TO maisonadrar;
  GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO maisonadrar;
  GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO maisonadrar;
  GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO maisonadrar;

  ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maisonadrar;
  ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO maisonadrar;

  -- Optional: make maisonadrar owner of everything postgres currently owns (local dev).
  -- REASSIGN OWNED BY postgres TO maisonadrar;
END $$;
