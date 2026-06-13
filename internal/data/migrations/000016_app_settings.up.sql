-- Key-value application settings (admin-managed)

CREATE TABLE IF NOT EXISTS app_settings (
  key text PRIMARY KEY,
  value_int int,
  value_text text,
  value_json jsonb,
  updated_at timestamptz DEFAULT now()
);

CREATE OR REPLACE FUNCTION app_settings_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS app_settings_updated_at ON app_settings;
CREATE TRIGGER app_settings_updated_at
  BEFORE UPDATE ON app_settings
  FOR EACH ROW EXECUTE PROCEDURE app_settings_updated_at();

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE app_settings TO maisonadrar;

-- Seed free shipping threshold (cents) if missing.
INSERT INTO app_settings (key, value_int)
VALUES ('free_shipping_threshold_cents', 500000)
ON CONFLICT (key) DO NOTHING;

