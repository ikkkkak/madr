-- Add notification_enabled to users (for push notification preference)
ALTER TABLE users ADD COLUMN IF NOT EXISTS notification_enabled boolean NOT NULL DEFAULT false;

-- Add quartier (neighborhood) to addresses for clearer delivery location
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS quartier text;
