DROP TRIGGER IF EXISTS our_story_sections_updated_at ON our_story_sections;
DROP FUNCTION IF EXISTS our_story_sections_updated_at();
DROP TABLE IF EXISTS our_story_sections;

ALTER TABLE product_types
  DROP COLUMN IF EXISTS label,
  DROP COLUMN IF EXISTS banner_image_url,
  DROP COLUMN IF EXISTS description,
  DROP COLUMN IF EXISTS gender;
