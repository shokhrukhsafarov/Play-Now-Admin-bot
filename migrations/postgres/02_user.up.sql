CREATE TABLE if not exists "users" (
  "id" UUID PRIMARY KEY NOT NULL,
  "telegram_id" VARCHAR(30),
  "language_code" VARCHAR(2),
  "full_name" VARCHAR(150),
  "birthday" VARCHAR(10),
  "phone_number" VARCHAR(20) UNIQUE,
  "role_id" UUID REFERENCES "role" ("id"),
  "active" SMALLINT DEFAULT 1,
  "username" VARCHAR(30),
  "password" VARCHAR,
  "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
  "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP)
);
