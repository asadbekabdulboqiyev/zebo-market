BEGIN;

-- Remax Jizzax (real place in Zebo Mall area, Jizzax)
INSERT INTO users (telegram_id, username, first_name, last_name, phone_number, language_code)
VALUES (-100009, 'remax_jizzax', 'Remax', 'Jizzax', '+998919406006', 'uz')
ON CONFLICT (telegram_id) DO UPDATE SET username=EXCLUDED.username, first_name=EXCLUDED.first_name, phone_number=EXCLUDED.phone_number;

INSERT INTO shops (
  mall_id, owner_user_id, shop_name, floor, shop_number, phone_number,
  telegram_channel_id, telegram_channel_title, subscription_tier, subscription_expires_at,
  is_verified, rating_avg, rating_count, free_listing_limit,
  logo_url, cover_url, description, working_hours, map_url
)
SELECT m.id, u.id,
  'Remax Jizzax',
  '1',
  '27',
  '+998919406006',
  NULL::bigint,
  'Remax Jizzax',
  'START',
  NOW() + INTERVAL '30 days',
  true,
  3.7,
  3,
  3,
  'https://upload.wikimedia.org/wikipedia/commons/thumb/5/53/Remax_logo.svg/512px-Remax_logo.svg.png',
  'https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?w=1200&q=80&auto=format&fit=crop',
  'Remax Jizzax — telefonlar, aksessuarlar va gadjetlar. Zebo savdo markazi ichida.',
  '09:00-21:00 (har kuni)',
  'https://www.google.com/maps/place?q=place_id:ChIJoc587ZyWsjgR1N3jaA_ISFU'
FROM malls m, users u
WHERE m.slug='zebo-jizzakh' AND u.username='remax_jizzax'
ON CONFLICT (mall_id, shop_number) DO UPDATE SET
  shop_name=EXCLUDED.shop_name,
  owner_user_id=EXCLUDED.owner_user_id,
  phone_number=EXCLUDED.phone_number,
  subscription_tier=EXCLUDED.subscription_tier,
  subscription_expires_at=EXCLUDED.subscription_expires_at,
  is_verified=EXCLUDED.is_verified,
  rating_avg=EXCLUDED.rating_avg,
  rating_count=EXCLUDED.rating_count,
  logo_url=EXCLUDED.logo_url,
  cover_url=EXCLUDED.cover_url,
  description=EXCLUDED.description,
  working_hours=EXCLUDED.working_hours,
  map_url=EXCLUDED.map_url,
  updated_at=NOW();

-- Remax phones with real product images
WITH mall AS (SELECT id FROM malls WHERE slug='zebo-jizzakh'),
shop AS (SELECT s.id FROM shops s JOIN mall m ON m.id=s.mall_id WHERE s.shop_number='27' LIMIT 1)
INSERT INTO phones (
  shop_id, mall_id, raw_text, brand, model, model_canonical,
  storage_gb, ram_gb, condition, battery_health, has_box_docs, imei_registered,
  price_usd, price_uzs, exchange_rate_used, status, vip_until, image_url, posted_at
)
SELECT (SELECT id FROM shop), (SELECT id FROM mall), p.raw_text, p.brand, p.model, lower(p.brand || ' ' || p.model),
  p.storage_gb, p.ram_gb, p.condition::phone_condition, p.battery_health, p.has_box_docs, p.imei_registered,
  p.price_usd, p.price_uzs, 12600, 'ACTIVE', p.vip_until, p.image_url, p.posted_at
FROM (VALUES
  ('iPhone 15 Pro 128GB yangi Natural Titanium', 'Apple','iPhone 15 Pro',128,8,'NEW',100,true,true,990,12474000, NOW()+INTERVAL '24 hours', 'https://store.storeimages.cdn-apple.com/4982/as-images.apple.com/is/iphone-15-pro-finish-select-202309-6-1inch-naturaltitanium?wid=800&hei=800&fmt=jpeg&qlt=90&.v=1692845702708', NOW()-INTERVAL '25 minutes'),
  ('iPhone 14 128GB Midnight b/u ideal', 'Apple','iPhone 14',128,6,'USED',91,true,true,545,6867000, NULL, 'https://fdn2.gsmarena.com/vv/bigpic/apple-iphone-14.jpg', NOW()-INTERVAL '3 hours'),
  ('Samsung Galaxy S24 256GB yangi', 'Samsung','Galaxy S24',256,8,'NEW',100,true,true,760,9576000, NOW()+INTERVAL '12 hours', 'https://fdn2.gsmarena.com/vv/bigpic/samsung-galaxy-s24-5g-sm-s921.jpg', NOW()-INTERVAL '1 hour'),
  ('Samsung Galaxy A55 256GB yangi Awesome Navy', 'Samsung','Galaxy A55',256,8,'NEW',100,true,true,415,5229000, NULL, 'https://fdn2.gsmarena.com/vv/bigpic/samsung-galaxy-a55.jpg', NOW()-INTERVAL '5 hours'),
  ('Redmi Note 13 Pro 256GB yangi', 'Redmi','Redmi Note 13 Pro',256,8,'NEW',100,true,true,315,3969000, NULL, 'https://fdn2.gsmarena.com/vv/bigpic/xiaomi-redmi-note-13-pro-5g.jpg', NOW()-INTERVAL '2 hours'),
  ('Xiaomi 14 256GB yangi', 'Xiaomi','14',256,12,'NEW',100,true,true,799,10067400, NULL, 'https://fdn2.gsmarena.com/vv/bigpic/xiaomi-14.jpg', NOW()-INTERVAL '6 hours'),
  ('iPhone 13 128GB batareya 88% karobka bor', 'Apple','iPhone 13',128,4,'USED',88,true,true,420,5292000, NULL, 'https://fdn2.gsmarena.com/vv/bigpic/apple-iphone-13.jpg', NOW()-INTERVAL '1 day')
) AS p(raw_text, brand, model, storage_gb, ram_gb, condition, battery_health, has_box_docs, imei_registered, price_usd, price_uzs, vip_until, image_url, posted_at)
WHERE NOT EXISTS (
  SELECT 1 FROM phones ph WHERE ph.shop_id = (SELECT id FROM shop) AND ph.raw_text = p.raw_text
);

COMMIT;
