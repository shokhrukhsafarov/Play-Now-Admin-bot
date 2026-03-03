CREATE TABLE if not exists "complex" (
  "id" UUID PRIMARY KEY NOT NULL,
  "owner_id" VARCHAR, 
  "name" VARCHAR(150),
  "rating" NUMERIC(2, 1) DEFAULT 5,
  "phone_number" VARCHAR(13),
  "plastic_card" VARCHAR(16) NOT NULL,
  "img_urls" TEXT[] NOT NULL,
  "cost" NUMERIC NOT NULL CHECK ("cost" > 0),
  "long" FLOAT,
  "lat" FLOAT,
  "address" VARCHAR,
  "description" TEXT,
  "duration_minute" INT, -- minute
  "from_time" TIME,
  "to_time" TIME, 
  "regions_id" UUID REFERENCES "regions" ("id") ON DELETE CASCADE,
  "category_id" UUID REFERENCES "category" ("id") ON DELETE CASCADE,
  "active" SMALLINT DEFAULT 1,
  "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
  "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP)
);