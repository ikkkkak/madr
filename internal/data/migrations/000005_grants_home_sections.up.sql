-- Grant privileges on new content tables to the app role.
-- This fixes: permission denied for table home_sections (SQLSTATE 42501)

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
  home_sections,
  home_section_products
TO maisonadrar;

-- Also grant Our Story tables (created earlier) for consistency.
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
  our_story_sections
TO maisonadrar;

