ALTER TABLE orders DROP COLUMN IF EXISTS payment_proof_url;
ALTER TABLE orders DROP COLUMN IF EXISTS payment_method_id;
DROP TABLE IF EXISTS payment_methods;

