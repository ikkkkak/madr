-- Track which devices have logged into which user accounts.
CREATE TABLE IF NOT EXISTS user_devices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  device_id TEXT NOT NULL,
  device_type TEXT NOT NULL,
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, device_id)
);

CREATE INDEX IF NOT EXISTS idx_user_devices_device_id ON user_devices(device_id);

-- Grant privileges on user_devices to the app role
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
  user_devices
TO maisonadrar;


