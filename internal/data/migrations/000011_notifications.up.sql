-- Notification subscriptions: devices that accept push notifications
CREATE TABLE IF NOT EXISTS notification_subscriptions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid REFERENCES users(id) ON DELETE CASCADE,
  phone_number text,
  push_token text NOT NULL,
  device_info text,
  platform text NOT NULL CHECK (platform IN ('ios', 'android', 'web')),
  is_active boolean NOT NULL DEFAULT true,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- No duplicate push tokens across all users/devices
CREATE UNIQUE INDEX IF NOT EXISTS idx_notification_subscriptions_push_token_unique
  ON notification_subscriptions (push_token);

-- Fast lookups by user
CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_user_id
  ON notification_subscriptions (user_id);

-- Campaigns / segmentation
CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_active_platform
  ON notification_subscriptions (is_active, platform);

CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_phone
  ON notification_subscriptions (phone_number);

-- Notifications history
CREATE TABLE IF NOT EXISTS notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid REFERENCES users(id) ON DELETE SET NULL,
  subscription_id uuid REFERENCES notification_subscriptions(id) ON DELETE SET NULL,
  push_token text NOT NULL,
  title text NOT NULL,
  message text NOT NULL,
  type text NOT NULL CHECK (type IN ('order_update','marketing','system')),
  data_payload_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  status text NOT NULL CHECK (status IN ('pending','sent','failed')),
  error_message text,
  created_at timestamptz NOT NULL DEFAULT now(),
  sent_at timestamptz
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_id
  ON notifications (user_id);

CREATE INDEX IF NOT EXISTS idx_notifications_type_created
  ON notifications (type, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notifications_status
  ON notifications (status);

-- Grant privileges on notification tables to the app role
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
  notification_subscriptions,
  notifications
TO maisonadrar;

