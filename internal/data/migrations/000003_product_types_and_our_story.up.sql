-- Extend product_types: label, banner_image_url, description, gender
ALTER TABLE product_types
  ADD COLUMN IF NOT EXISTS label text,
  ADD COLUMN IF NOT EXISTS banner_image_url text,
  ADD COLUMN IF NOT EXISTS description text,
  ADD COLUMN IF NOT EXISTS gender text;

-- Our Story sections (admin-managed content for frontend)
CREATE TABLE IF NOT EXISTS our_story_sections (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title_en varchar(500),
  title_fr varchar(500),
  title_ar varchar(500),
  subtitle_en varchar(500),
  subtitle_fr varchar(500),
  subtitle_ar varchar(500),
  description_en text,
  description_fr text,
  description_ar text,
  banner_image varchar(1000),
  video_url varchar(1000),
  "order" int NOT NULL DEFAULT 1,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_our_story_sections_order ON our_story_sections("order");

CREATE OR REPLACE FUNCTION our_story_sections_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS our_story_sections_updated_at ON our_story_sections;
CREATE TRIGGER our_story_sections_updated_at
  BEFORE UPDATE ON our_story_sections
  FOR EACH ROW EXECUTE PROCEDURE our_story_sections_updated_at();
