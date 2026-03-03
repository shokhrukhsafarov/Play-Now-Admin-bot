CREATE TABLE if not exists "category" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" VARCHAR(30),
  "name_uz" VARCHAR(30),
  "name_ru" VARCHAR(30),
  "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
  "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP)
);

INSERT INTO "category"(id, name, name_uz, name_ru) VALUES 
('11db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'football_open', '🏟 ochiq stadion', '🏟 открытый стадион'),
('5f806c4b-c1f2-4dad-8329-562bf6f90e63', 'futzal', '🏐 futzal', '🏐 футзал'),
('14db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'football_close', '🏟 yopiq stadion', '🏟 закрытый стадион');