-- Home sections: admin-curated collections displayed on Home
CREATE TABLE IF NOT EXISTS home_sections (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title_en varchar(500),
  title_fr varchar(500),
  title_ar varchar(500),
  description_en text,
  description_fr text,
  description_ar text,
  banner_image_url varchar(1000),
  "order" int NOT NULL DEFAULT 1,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_home_sections_order ON home_sections("order");
CREATE INDEX IF NOT EXISTS idx_home_sections_active ON home_sections(is_active);

CREATE TABLE IF NOT EXISTS home_section_products (
  home_section_id uuid NOT NULL REFERENCES home_sections(id) ON DELETE CASCADE,
  product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  position int NOT NULL DEFAULT 0,
  created_at timestamptz DEFAULT now(),
  PRIMARY KEY (home_section_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_home_section_products_section ON home_section_products(home_section_id);
CREATE INDEX IF NOT EXISTS idx_home_section_products_product ON home_section_products(product_id);

CREATE OR REPLACE FUNCTION home_sections_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS home_sections_updated_at ON home_sections;
CREATE TRIGGER home_sections_updated_at
  BEFORE UPDATE ON home_sections
  FOR EACH ROW EXECUTE PROCEDURE home_sections_updated_at();

