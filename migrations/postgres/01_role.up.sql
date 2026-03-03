CREATE TABLE if not exists "role" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" VARCHAR(60) NOT NULL,
  "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
  "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP)
);

INSERT INTO "role"("id", "name") 
VALUES ('94db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'ADMIN');