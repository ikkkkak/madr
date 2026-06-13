-- Add thumbnail image URL to product_types (used by mobile drawer & chips).
ALTER TABLE product_types
  ADD COLUMN IF NOT EXISTS image_url text;

-- Grant privileges to app role
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
  product_types
TO maisonadrar;

