ALTER TABLE products
  DROP COLUMN IF EXISTS name_en,
  DROP COLUMN IF EXISTS name_fr,
  DROP COLUMN IF EXISTS name_ar,
  DROP COLUMN IF EXISTS description_en,
  DROP COLUMN IF EXISTS description_fr,
  DROP COLUMN IF EXISTS description_ar;

ALTER TABLE product_types
  DROP COLUMN IF EXISTS name_en,
  DROP COLUMN IF EXISTS name_fr,
  DROP COLUMN IF EXISTS name_ar,
  DROP COLUMN IF EXISTS label_en,
  DROP COLUMN IF EXISTS label_fr,
  DROP COLUMN IF EXISTS label_ar,
  DROP COLUMN IF EXISTS description_en,
  DROP COLUMN IF EXISTS description_fr,
  DROP COLUMN IF EXISTS description_ar;

