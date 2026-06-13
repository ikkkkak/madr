DROP INDEX IF EXISTS idx_products_best_seller;

ALTER TABLE products
  DROP COLUMN IF EXISTS is_best_seller;

