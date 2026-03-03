CREATE TYPE ORDER_STATUS AS ENUM ('pending', 'accepted', 'cancelled');
CREATE TYPE PAYMENT_METHOD AS ENUM ('cash', 'card');

CREATE TABLE IF NOT EXISTS "order" (
  "id" UUID PRIMARY KEY NOT NULL,
  "owner_id" VARCHAR NOT NULL,
  "is_admin" BOOLEAN DEFAULT FALSE,
  "date" DATE,
  "time" TEXT[], -- TEXT 16:00-17:00; 17:00-18:00 ["10:00-11:00", "11:00-12:00"]
  "price" NUMERIC,
  "img_url" TEXT,
  "status" ORDER_STATUS DEFAULT 'pending',
  "payment_method" PAYMENT_METHOD DEFAULT 'cash',
  "reason" TEXT,  -- if cancelled
  "complex_id" UUID REFERENCES "complex" ("id") ON DELETE CASCADE,
  "client_id" UUID REFERENCES "users" ("id") ON DELETE CASCADE,
  "phone_number" VARCHAR,  -- this is the client's phone number
  "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO "order" (
  "id",
  "owner_id",
  "is_admin",
  "date",
  "time",
  "price",
  "complex_id",
  "client_id",
  "phone_number"
) VALUES (
  'd2f02c53-ba21-4510-8f29-2cdf8e3a7d7a',
  '266798451',
  false,
  '2024-01-05',
  ARRAY['9-10', '10-11'],
  220000,
  '53f02299-662e-4304-af5b-38d2ce8b7d48',
  '4f89d7ed-2e00-44f3-aae6-06f9a8b8a3ec',
  '900976035'
), (
  'e7226d64-bdc2-4fc9-a122-1b080fa83931',
  '266798451',
  false,
  '2024-01-28',
  ARRAY['11-12', '12-13'],
  190000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  '0708bfb7-e44c-4cc2-90a5-e291f694bf5b',
  '266798451',
  false,
  '2024-01-29',
  ARRAY['20-21', '21-22', '23-24'],
  205000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  'fc3552a9-769e-4fae-a7fa-30cdff5c6fa9',
  '266798451',
  false,
  '2024-01-29',
  ARRAY['14-15', '15-16'],
  180000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  'd15d41ff-3a79-4792-aec8-266295a64c4a',
  '266798451',
  false,
  '2024-01-30',
  ARRAY['18-19', '19-20'],
  195000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  '12da5e4f-4e02-4833-a4fd-c64c26a1bec4',
  '266798451',
  false,
  '2024-01-30',
  ARRAY['20-21', '21-22'],
  210000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  '8c8095a7-ecaf-4ded-ab5e-39720bbc9b4c',
  '266798451',
  false,
  '2024-02-01',
  ARRAY['22-23', '23-24'],
  230000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  '46fefc8e-0bab-4637-af85-73e3e1489a28',
  '266798451',
  false,
  '2024-02-01',
  ARRAY['8-9', '9-10'],
  200000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  'ec0686db-e90e-4981-a420-2af02f02d993',
  '266798451',
  false,
  '2024-02-02',
  ARRAY['16-17', '17-18'],
  225000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
), (
  'ab1ee3ca-6766-4feb-8c9c-f757165a6f11',
  '266798451',
  false,
  '2024-02-02',
  ARRAY['19-20', '20-21'],
  240000,
  '3ad61a5e-2d21-4f12-8adc-a485d0613622',
  '19c03733-b38e-4b97-ac64-17237df188ca',
  '900976035'
);