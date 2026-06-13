-- Store Expo push token per user (for push notifications)
ALTER TABLE users ADD COLUMN IF NOT EXISTS expo_push_token text;




