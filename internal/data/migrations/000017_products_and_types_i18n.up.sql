-- Add multilingual fields for products and product types.
-- Keep existing name/description columns for backward compatibility.

-- Products
ALTER TABLE products
  ADD COLUMN IF NOT EXISTS name_en varchar(500),
  ADD COLUMN IF NOT EXISTS name_fr varchar(500),
  ADD COLUMN IF NOT EXISTS name_ar varchar(500),
  ADD COLUMN IF NOT EXISTS description_en text,
  ADD COLUMN IF NOT EXISTS description_fr text,
  ADD COLUMN IF NOT EXISTS description_ar text;

-- Backfill from legacy columns when empty.
UPDATE products
SET
  name_en = COALESCE(NULLIF(TRIM(name_en), ''), name),
  name_fr = COALESCE(NULLIF(TRIM(name_fr), ''), name),
  description_en = COALESCE(description_en, description),
  description_fr = COALESCE(description_fr, description)
WHERE (name_en IS NULL OR TRIM(name_en) = '')
   OR (name_fr IS NULL OR TRIM(name_fr) = '')
   OR (description_en IS NULL)
   OR (description_fr IS NULL);

-- Product types
ALTER TABLE product_types
  ADD COLUMN IF NOT EXISTS name_en varchar(500),
  ADD COLUMN IF NOT EXISTS name_fr varchar(500),
  ADD COLUMN IF NOT EXISTS name_ar varchar(500),
  ADD COLUMN IF NOT EXISTS label_en varchar(500),
  ADD COLUMN IF NOT EXISTS label_fr varchar(500),
  ADD COLUMN IF NOT EXISTS label_ar varchar(500),
  ADD COLUMN IF NOT EXISTS description_en text,
  ADD COLUMN IF NOT EXISTS description_fr text,
  ADD COLUMN IF NOT EXISTS description_ar text;

-- Backfill from legacy columns when empty.
UPDATE product_types
SET
  name_en = COALESCE(NULLIF(TRIM(name_en), ''), name),
  name_fr = COALESCE(NULLIF(TRIM(name_fr), ''), name),
  label_en = COALESCE(NULLIF(TRIM(label_en), ''), label),
  label_fr = COALESCE(NULLIF(TRIM(label_fr), ''), label),
  description_en = COALESCE(description_en, description),
  description_fr = COALESCE(description_fr, description)
WHERE (name_en IS NULL OR TRIM(name_en) = '')
   OR (name_fr IS NULL OR TRIM(name_fr) = '')
   OR (label_en IS NULL OR TRIM(label_en) = '')
   OR (label_fr IS NULL OR TRIM(label_fr) = '')
   OR (description_en IS NULL)
   OR (description_fr IS NULL);

