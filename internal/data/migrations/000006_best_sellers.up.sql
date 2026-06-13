-- Add is_best_seller flag on products
ALTER TABLE products
  ADD COLUMN IF NOT EXISTS is_best_seller boolean NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_products_best_seller
  ON products(is_best_seller)
  WHERE deleted_at IS NULL AND is_active = true;

