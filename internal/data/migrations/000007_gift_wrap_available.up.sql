-- Add gift wrap option per product (emballage cadeau)
ALTER TABLE products
ADD COLUMN IF NOT EXISTS gift_wrap_available boolean NOT NULL DEFAULT true;

COMMENT ON COLUMN products.gift_wrap_available IS 'Whether gift wrap (emballage cadeau) can be requested for this product';
