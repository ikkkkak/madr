-- Per-quartier delivery fees under Mauritanian cities (city -> many quartiers).

CREATE TABLE IF NOT EXISTS delivery_quartiers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  city_zone_id uuid NOT NULL REFERENCES cities_zones(id) ON DELETE CASCADE,
  name text NOT NULL,
  delivery_fee_cents int NOT NULL DEFAULT 0,
  sort_order int NOT NULL DEFAULT 0,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now(),
  UNIQUE (city_zone_id, name)
);

CREATE INDEX IF NOT EXISTS idx_delivery_quartiers_city ON delivery_quartiers(city_zone_id);

DROP TRIGGER IF EXISTS delivery_quartiers_updated_at ON delivery_quartiers;
CREATE TRIGGER delivery_quartiers_updated_at
  BEFORE UPDATE ON delivery_quartiers
  FOR EACH ROW EXECUTE PROCEDURE set_updated_at();

-- Mauritanian cities: insert only missing names (seed may already have Nouakchott, Nouadhibou, etc.)
INSERT INTO cities_zones (name, type, default_shipping_fee_cents)
SELECT v.name, v.type, v.fee
FROM (VALUES
  ('Nouakchott', 'city', 10000),
  ('Nouadhibou', 'city', 10000),
  ('Rosso', 'city', 15000),
  ('Atar', 'city', 20000),
  ('Kiffa', 'city', 18000),
  ('Néma', 'city', 22000),
  ('Zouérat', 'city', 20000),
  ('Akjoujt', 'city', 18000)
) AS v(name, type, fee)
WHERE NOT EXISTS (SELECT 1 FROM cities_zones cz WHERE cz.name = v.name);

-- Align type + default fee for known cities (whether just inserted or from older seed)
UPDATE cities_zones cz
SET type = 'city',
    default_shipping_fee_cents = v.fee,
    updated_at = now()
FROM (VALUES
  ('Nouakchott', 10000),
  ('Nouadhibou', 10000),
  ('Rosso', 15000),
  ('Atar', 20000),
  ('Kiffa', 18000),
  ('Néma', 22000),
  ('Zouérat', 20000),
  ('Akjoujt', 18000)
) AS v(name, fee)
WHERE cz.name = v.name;

-- Quartiers for Nouakchott (pick one city row if duplicates ever existed)
INSERT INTO delivery_quartiers (city_zone_id, name, delivery_fee_cents, sort_order)
SELECT cid, v.name, v.fee, v.ord
FROM (
  SELECT id AS cid FROM cities_zones WHERE name = 'Nouakchott' ORDER BY created_at ASC LIMIT 1
) city
CROSS JOIN (VALUES
  ('Tevragh Zeina', 10000, 1),
  ('Dar Naim', 10000, 2),
  ('Sebkha', 15000, 3),
  ('Ksar', 10000, 4),
  ('El Mina', 10000, 5),
  ('Teyarett', 12000, 6)
) AS v(name, fee, ord)
ON CONFLICT (city_zone_id, name) DO UPDATE SET
  delivery_fee_cents = EXCLUDED.delivery_fee_cents,
  sort_order = EXCLUDED.sort_order;

INSERT INTO delivery_quartiers (city_zone_id, name, delivery_fee_cents, sort_order)
SELECT cid, 'Centre-ville', 10000, 1
FROM (
  SELECT id AS cid FROM cities_zones WHERE name = 'Nouadhibou' ORDER BY created_at ASC LIMIT 1
) city
ON CONFLICT (city_zone_id, name) DO NOTHING;
