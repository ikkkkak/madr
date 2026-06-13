-- Seed roles
INSERT INTO roles (id, name, permissions) VALUES
  ('11111111-1111-1111-1111-111111111101', 'customer', '["read:profile","read:orders","write:cart","read:products"]'),
  ('11111111-1111-1111-1111-111111111102', 'admin', '["admin"]'),
  ('11111111-1111-1111-1111-111111111103', 'fulfillment', '["read:orders","write:orders","upload:ticket"]'),
  ('11111111-1111-1111-1111-111111111104', 'support', '["read:orders","read:users"]')
ON CONFLICT (name) DO NOTHING;

-- Seed cities_zones (Nouakchott areas + Nouadhibou)
INSERT INTO cities_zones (id, name, type, default_shipping_fee_cents) VALUES
  (gen_random_uuid(), 'Tevragh-Zeina', 'zone', 10000),
  (gen_random_uuid(), 'Dar Naim', 'zone', 10000),
  (gen_random_uuid(), 'Sebkha', 'zone', 15000),
  (gen_random_uuid(), 'Nouadhibou', 'city', 10000),
  (gen_random_uuid(), 'Nouakchott', 'city', 10000)
ON CONFLICT DO NOTHING;

-- Seed delivery provider (1er Classe for Nouadhibou)
INSERT INTO delivery_providers (id, name, type, metadata) VALUES
  ('22222222-2222-2222-2222-222222222201', '1er Classe', 'courier', '{"requires_ticket_upload": true}')
ON CONFLICT DO NOTHING;

-- Seed product types
INSERT INTO product_types (id, name) VALUES
  (gen_random_uuid(), 'perfume'),
  (gen_random_uuid(), 'coffret'),
  (gen_random_uuid(), 'room_spray'),
  (gen_random_uuid(), 'furniture_spray'),
  (gen_random_uuid(), 'body_mist'),
  (gen_random_uuid(), 'hair_mist'),
  (gen_random_uuid(), 'eau_de_parfum'),
  (gen_random_uuid(), 'eau_de_toilette'),
  (gen_random_uuid(), 'bakharat')
ON CONFLICT (name) DO NOTHING;
