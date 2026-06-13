-- Grant the application role access to every table/sequence in public.
-- Fixes: permission denied for table cities_zones (SQLSTATE 42501) and similar
-- when migrations were run as postgres but the API connects as maisonadrar.

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maisonadrar') THEN
    GRANT USAGE ON SCHEMA public TO maisonadrar;
    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO maisonadrar;
    GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO maisonadrar;
    GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO maisonadrar;
    ALTER DEFAULT PRIVILEGES IN SCHEMA public
      GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO maisonadrar;
    ALTER DEFAULT PRIVILEGES IN SCHEMA public
      GRANT USAGE, SELECT ON SEQUENCES TO maisonadrar;
  END IF;
END $$;
