-- Ensure known Mauritanian hubs are typed as cities so /public/delivery-zones lists them.
-- Safe if 019 already ran; fixes legacy DBs where type was wrong or only quartier rows existed as zones.
UPDATE cities_zones SET type = 'city', updated_at = now()
WHERE name IN (
  'Nouakchott', 'Nouadhibou', 'Rosso', 'Atar', 'Kiffa', 'Néma', 'Zouérat', 'Akjoujt'
);
