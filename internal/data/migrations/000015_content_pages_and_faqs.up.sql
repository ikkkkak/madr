-- Content pages and FAQs (admin-managed, multi-language)
-- Used by mobile Profile -> Legal/Info screens.

CREATE TABLE IF NOT EXISTS content_pages (
  slug text PRIMARY KEY,
  title_en varchar(500),
  title_fr varchar(500),
  title_ar varchar(500),
  body_en text,
  body_fr text,
  body_ar text,
  updated_at timestamptz DEFAULT now()
);

CREATE OR REPLACE FUNCTION content_pages_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS content_pages_updated_at ON content_pages;
CREATE TRIGGER content_pages_updated_at
  BEFORE UPDATE ON content_pages
  FOR EACH ROW EXECUTE PROCEDURE content_pages_updated_at();

CREATE TABLE IF NOT EXISTS faqs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "order" int NOT NULL DEFAULT 1,
  is_active boolean NOT NULL DEFAULT true,
  question_en text,
  question_fr text,
  question_ar text,
  answer_en text,
  answer_fr text,
  answer_ar text,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_faqs_order ON faqs("order");
CREATE INDEX IF NOT EXISTS idx_faqs_active ON faqs(is_active);

CREATE OR REPLACE FUNCTION faqs_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS faqs_updated_at ON faqs;
CREATE TRIGGER faqs_updated_at
  BEFORE UPDATE ON faqs
  FOR EACH ROW EXECUTE PROCEDURE faqs_updated_at();

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
  content_pages,
  faqs
TO maisonadrar;

-- Seed standard pages if missing.
INSERT INTO content_pages (slug, title_en, title_fr, title_ar, body_en, body_fr, body_ar)
VALUES
  ('privacy-policy', 'Privacy Policy', 'Politique de confidentialité', 'سياسة الخصوصية', '', '', ''),
  ('terms-of-service', 'Terms of Service', 'Conditions d''utilisation', 'شروط الخدمة', '', '', ''),
  ('about-us', 'About us', 'À propos', 'من نحن', '', '', ''),
  ('return-policy', 'Return policy', 'Politique de retour', 'سياسة الإرجاع', '', '', ''),
  ('secure-payment', 'Secure payment', 'Paiement sécurisé', 'الدفع الآمن', '', '', ''),
  ('store-pickup', 'Store pickup', 'Retrait en magasin', 'الاستلام من المتجر', '', '', '')
ON CONFLICT (slug) DO NOTHING;

