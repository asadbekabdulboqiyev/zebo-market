-- Zebo-Market demo/seed data: Zebo Mall (Jizzax) shops + phones
-- Safe to run multiple times (idempotent where possible).

BEGIN;

-- Ensure mall exists
INSERT INTO malls (slug, name, city, address) VALUES
('zebo-jizzakh', 'Zebo Savdo Markazi', 'Jizzax', 'Jizzax shahri, Zebo savdo markazi')
ON CONFLICT (slug) DO NOTHING;

-- Seller users (demo). telegram_id values are negative placeholders to avoid clashing with real users.
INSERT INTO users (telegram_id, username, first_name, last_name, phone_number, language_code)
VALUES
(-100001, 'jizzax_mobile_service', 'Jizzax', 'Mobile Service', '+998902979899', 'uz'),
(-100002, 'iphone_house_jzx', 'iPhone', 'House', '+998901112233', 'uz'),
(-100003, 'samsung_store_zebo', 'Samsung', 'Store', '+998902223344', 'uz'),
(-100004, 'mobile_city_jzx', 'Mobile', 'City', '+998903334455', 'uz'),
(-100005, 'smartfon_lux_jzx', 'Smartfon', 'Lux', '+998904445566', 'uz'),
(-100006, 'apple_zone_jzx', 'Apple', 'Zone', '+998905556677', 'uz'),
(-100007, 'xiaomi_center_zebo', 'Xiaomi', 'Center', '+998906667788', 'uz'),
(-100008, 'telefon_bozori_1', 'Telefon', 'Bozori', '+998907778899', 'uz')
ON CONFLICT (telegram_id) DO UPDATE SET username=EXCLUDED.username, first_name=EXCLUDED.first_name, last_name=EXCLUDED.last_name, phone_number=EXCLUDED.phone_number;

-- Shops
INSERT INTO shops (mall_id, owner_user_id, shop_name, floor, shop_number, phone_number, telegram_channel_id, telegram_channel_title, subscription_tier, subscription_expires_at, is_verified, rating_avg, rating_count, free_listing_limit)
SELECT m.id, u.id, s.shop_name, s.floor, s.shop_number, s.phone_number, s.channel_id, s.channel_title, s.tier::subscription_tier, s.expires_at, s.verified, s.rating_avg, s.rating_count, 3
FROM (VALUES
  ('jizzax_mobile_service', 'Jizzax Mobile Service', '2', '46', '+998902979899', NULL::bigint, 'Jizzax Mobile Service', 'PRO',   NOW() + INTERVAL '30 days', true, 4.8, 24),
  ('iphone_house_jzx',      'iPhone House Jizzax',   '2', '12', '+998901112233', NULL::bigint, 'iPhone House Jizzax',   'PRO',   NOW() + INTERVAL '30 days', true, 4.7, 18),
  ('samsung_store_zebo',    'Samsung Store Zebo',    '1', '05', '+998902223344', NULL::bigint, 'Samsung Store Zebo',    'START', NOW() + INTERVAL '30 days', true, 4.6, 15),
  ('mobile_city_jzx',       'Mobile City',           '1', '09', '+998903334455', NULL::bigint, 'Mobile City',           'START', NOW() + INTERVAL '30 days', true, 4.5, 12),
  ('smartfon_lux_jzx',      'Smartfon Lux',          '2', '21', '+998904445566', NULL::bigint, 'Smartfon Lux',          'PRO',   NOW() + INTERVAL '30 days', true, 4.9, 31),
  ('apple_zone_jzx',        'Apple Zone Jizzax',     '2', '18', '+998905556677', NULL::bigint, 'Apple Zone Jizzax',     'FREE',  NULL,                       true, 4.4, 9),
  ('xiaomi_center_zebo',    'Xiaomi Center Zebo',    '1', '14', '+998906667788', NULL::bigint, 'Xiaomi Center Zebo',    'START', NOW() + INTERVAL '30 days', true, 4.6, 14),
  ('telefon_bozori_1',      'Telefon Bozori #1',     '1', '03', '+998907778899', NULL::bigint, 'Telefon Bozori #1',     'FREE',  NULL,                       false,4.2, 6)
) AS s(owner_username, shop_name, floor, shop_number, phone_number, channel_id, channel_title, tier, expires_at, verified, rating_avg, rating_count)
JOIN users u ON u.username = s.owner_username
JOIN malls m ON m.slug = 'zebo-jizzakh'
ON CONFLICT (mall_id, shop_number) DO UPDATE SET
  shop_name=EXCLUDED.shop_name,
  owner_user_id=EXCLUDED.owner_user_id,
  floor=EXCLUDED.floor,
  phone_number=EXCLUDED.phone_number,
  subscription_tier=EXCLUDED.subscription_tier,
  subscription_expires_at=EXCLUDED.subscription_expires_at,
  is_verified=EXCLUDED.is_verified,
  rating_avg=EXCLUDED.rating_avg,
  rating_count=EXCLUDED.rating_count,
  updated_at=NOW();

-- Phones (demo inventory). Prices are approximate market-style UZS values.
-- Use a helper CTE to resolve shop ids.
WITH mall AS (SELECT id FROM malls WHERE slug='zebo-jizzakh'),
shop_ids AS (
  SELECT s.id, s.shop_number, s.shop_name
  FROM shops s JOIN mall m ON m.id=s.mall_id
)
INSERT INTO phones (
  shop_id, mall_id, raw_text, brand, model, model_canonical,
  storage_gb, ram_gb, condition, battery_health, has_box_docs, imei_registered,
  price_usd, price_uzs, exchange_rate_used, status, vip_until, posted_at
)
SELECT si.id, (SELECT id FROM mall), p.raw_text, p.brand, p.model, lower(p.brand || ' ' || p.model),
  p.storage_gb, p.ram_gb, p.condition::phone_condition, p.battery_health, p.has_box_docs, p.imei_registered,
  p.price_usd, p.price_uzs, 12600, 'ACTIVE', p.vip_until, p.posted_at
FROM (VALUES
  -- Jizzax Mobile Service (46)
  ('46','iPhone 15 Pro 256GB batareya 100% karobka dok bor yangi', 'Apple','iPhone 15 Pro',256,8,'NEW',100,true,true,1050,13230000, NOW()+INTERVAL '24 hours', NOW()-INTERVAL '20 minutes'),
  ('46','iPhone 14 Pro 128GB batareya 92% karobka bor ideal', 'Apple','iPhone 14 Pro',128,6,'USED',92,true,true,720,9072000, NULL, NOW()-INTERVAL '2 hours'),
  ('46','iPhone 13 128GB batareya 86% ideal holat', 'Apple','iPhone 13',128,4,'USED',86,false,true,430,5418000, NULL, NOW()-INTERVAL '1 day'),
  ('46','Samsung Galaxy S24 Ultra 256GB yangi karobka dok', 'Samsung','Galaxy S24 Ultra',256,12,'NEW',100,true,true,980,12348000, NOW()+INTERVAL '18 hours', NOW()-INTERVAL '35 minutes'),
  ('46','Redmi Note 13 Pro 256GB yangi', 'Redmi','Redmi Note 13 Pro',256,8,'NEW',100,true,true,320,4032000, NULL, NOW()-INTERVAL '3 hours'),
  ('46','iPhone 11 64GB batareya 79% yaxshi', 'Apple','iPhone 11',64,4,'USED',79,false,true,230,2898000, NULL, NOW()-INTERVAL '2 days'),

  -- iPhone House Jizzax (12)
  ('12','iPhone 15 128GB yangi karobka dok', 'Apple','iPhone 15',128,6,'NEW',100,true,true,820,10332000, NOW()+INTERVAL '20 hours', NOW()-INTERVAL '15 minutes'),
  ('12','iPhone 14 128GB batareya 90% karobka bor', 'Apple','iPhone 14',128,6,'USED',90,true,true,560,7056000, NULL, NOW()-INTERVAL '4 hours'),
  ('12','iPhone 13 Pro Max 256GB batareya 88% ideal', 'Apple','iPhone 13 Pro Max',256,6,'USED',88,true,true,690,8694000, NULL, NOW()-INTERVAL '6 hours'),
  ('12','iPhone 12 128GB batareya 84% b/u', 'Apple','iPhone 12',128,4,'USED',84,false,true,340,4284000, NULL, NOW()-INTERVAL '1 day'),
  ('12','iPhone XR 64GB batareya 81%', 'Apple','iPhone XR',64,3,'USED',81,false,true,210,2646000, NULL, NOW()-INTERVAL '3 days'),
  ('12','iPhone SE 2022 128GB yangi', 'Apple','iPhone SE 2022',128,4,'NEW',100,true,true,350,4410000, NULL, NOW()-INTERVAL '5 hours'),

  -- Samsung Store Zebo (05)
  ('05','Samsung Galaxy S23 256GB yangi', 'Samsung','Galaxy S23',256,8,'NEW',100,true,true,620,7812000, NULL, NOW()-INTERVAL '1 hour'),
  ('05','Samsung Galaxy A55 256GB yangi karobka', 'Samsung','Galaxy A55',256,8,'NEW',100,true,true,420,5292000, NOW()+INTERVAL '10 hours', NOW()-INTERVAL '25 minutes'),
  ('05','Samsung Galaxy A35 128GB yangi', 'Samsung','Galaxy A35',128,8,'NEW',100,true,true,320,4032000, NULL, NOW()-INTERVAL '7 hours'),
  ('05','Samsung Galaxy S21 Ultra 256GB b/u ideal', 'Samsung','Galaxy S21 Ultra',256,12,'USED',87,true,true,390,4914000, NULL, NOW()-INTERVAL '2 days'),
  ('05','Samsung Galaxy A15 128GB yangi', 'Samsung','Galaxy A15',128,6,'NEW',100,true,true,180,2268000, NULL, NOW()-INTERVAL '8 hours'),

  -- Mobile City (09)
  ('09','Redmi Note 13 128GB yangi', 'Redmi','Redmi Note 13',128,8,'NEW',100,true,true,210,2646000, NULL, NOW()-INTERVAL '50 minutes'),
  ('09','Redmi Note 12 Pro 256GB b/u korobka bor', 'Redmi','Redmi Note 12 Pro',256,8,'USED',95,true,true,240,3024000, NULL, NOW()-INTERVAL '9 hours'),
  ('09','Xiaomi 13T 256GB yangi', 'Xiaomi','13T',256,8,'NEW',100,true,true,470,5922000, NULL, NOW()-INTERVAL '3 hours'),
  ('09','Poco X6 Pro 512GB yangi', 'POCO','POCO X6 Pro',512,12,'NEW',100,true,true,360,4536000, NULL, NOW()-INTERVAL '6 hours'),
  ('09','Samsung Galaxy A54 256GB b/u', 'Samsung','Galaxy A54',256,8,'USED',92,true,true,290,3654000, NULL, NOW()-INTERVAL '2 days'),

  -- Smartfon Lux (21)
  ('21','iPhone 16 Pro Max 256GB yangi Desert Titanium', 'Apple','iPhone 16 Pro Max',256,8,'NEW',100,true,true,1350,17010000, NOW()+INTERVAL '24 hours', NOW()-INTERVAL '10 minutes'),
  ('21','iPhone 15 Pro Max 256GB batareya 96% karobka dok', 'Apple','iPhone 15 Pro Max',256,8,'USED',96,true,true,990,12474000, NOW()+INTERVAL '12 hours', NOW()-INTERVAL '30 minutes'),
  ('21','Samsung Galaxy S24 256GB yangi', 'Samsung','Galaxy S24',256,8,'NEW',100,true,true,760,9576000, NULL, NOW()-INTERVAL '2 hours'),
  ('21','Google Pixel 8 128GB yangi', 'Google','Pixel 8',128,8,'NEW',100,true,true,560,7056000, NULL, NOW()-INTERVAL '1 day'),
  ('21','Honor X9b 256GB yangi', 'Honor','X9b',256,12,'NEW',100,true,true,330,4158000, NULL, NOW()-INTERVAL '4 hours'),
  ('21','iPhone 14 Plus 128GB batareya 93%', 'Apple','iPhone 14 Plus',128,6,'USED',93,true,true,620,7812000, NULL, NOW()-INTERVAL '5 hours'),

  -- Apple Zone Jizzax (18)
  ('18','iPhone 13 128GB batareya 85% karobka bor', 'Apple','iPhone 13',128,4,'USED',85,true,true,420,5292000, NULL, NOW()-INTERVAL '3 hours'),
  ('18','iPhone 12 Pro 128GB batareya 82%', 'Apple','iPhone 12 Pro',128,6,'USED',82,false,true,410,5166000, NULL, NOW()-INTERVAL '1 day'),
  ('18','iPhone 11 Pro Max 256GB batareya 80%', 'Apple','iPhone 11 Pro Max',256,4,'USED',80,false,true,360,4536000, NULL, NOW()-INTERVAL '2 days'),
  ('18','iPhone X 64GB batareya 78%', 'Apple','iPhone X',64,3,'USED',78,false,false,170,2142000, NULL, NOW()-INTERVAL '4 days'),

  -- Xiaomi Center Zebo (14)
  ('14','Redmi Note 13 256GB yangi', 'Redmi','Redmi Note 13',256,8,'NEW',100,true,true,240,3024000, NOW()+INTERVAL '8 hours', NOW()-INTERVAL '40 minutes'),
  ('14','Redmi 13C 128GB yangi', 'Redmi','Redmi 13C',128,4,'NEW',100,true,true,130,1638000, NULL, NOW()-INTERVAL '2 hours'),
  ('14','Poco X6 256GB yangi', 'POCO','POCO X6',256,8,'NEW',100,true,true,290,3654000, NULL, NOW()-INTERVAL '5 hours'),
  ('14','Xiaomi 14 512GB yangi', 'Xiaomi','14',512,12,'NEW',100,true,true,850,10710000, NULL, NOW()-INTERVAL '1 day'),
  ('14','Redmi A3 64GB yangi', 'Redmi','Redmi A3',64,3,'NEW',100,true,true,95,1197000, NULL, NOW()-INTERVAL '6 hours'),

  -- Telefon Bozori #1 (03)
  ('03','Samsung Galaxy A05 64GB yangi', 'Samsung','Galaxy A05',64,4,'NEW',100,true,true,115,1449000, NULL, NOW()-INTERVAL '2 hours'),
  ('03','Redmi Note 11 128GB b/u', 'Redmi','Redmi Note 11',128,4,'USED',90,false,true,140,1764000, NULL, NOW()-INTERVAL '3 days'),
  ('03','Samsung Galaxy A14 128GB yangi', 'Samsung','Galaxy A14',128,4,'NEW',100,true,true,165,2079000, NULL, NOW()-INTERVAL '1 day'),
  ('03','Honor X6b 128GB yangi', 'Honor','X6b',128,4,'NEW',100,true,true,150,1890000, NULL, NOW()-INTERVAL '7 hours'),
  ('03','iPhone 11 128GB batareya 75%', 'Apple','iPhone 11',128,4,'USED',75,false,true,260,3276000, NULL, NOW()-INTERVAL '2 days')
) AS p(shop_number, raw_text, brand, model, storage_gb, ram_gb, condition, battery_health, has_box_docs, imei_registered, price_usd, price_uzs, vip_until, posted_at)
JOIN shop_ids si ON si.shop_number = p.shop_number
WHERE NOT EXISTS (
  SELECT 1 FROM phones ph WHERE ph.shop_id = si.id AND ph.raw_text = p.raw_text
);

COMMIT;
