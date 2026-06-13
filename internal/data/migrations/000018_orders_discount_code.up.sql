-- Store discount code used at checkout (for admin/audit).

ALTER TABLE orders
  ADD COLUMN IF NOT EXISTS discount_code text;

CREATE INDEX IF NOT EXISTS idx_orders_discount_code ON orders(discount_code);

