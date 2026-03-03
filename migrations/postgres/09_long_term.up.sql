CREATE TABLE IF NOT EXISTS "long_term" (
    "id" UUID PRIMARY KEY NOT NULL,
    "owner_id" VARCHAR NOT NULL,
    "client_id" UUID REFERENCES "users" ("id") ON DELETE CASCADE NULL,
    "phone_number" VARCHAR NOT NULL, -- this is the client's phone number
    "day" day_of_week NOT NULL,
    "time" TEXT[] NOT NULL,
    "complex_id" UUID REFERENCES "complex" ("id") ON DELETE CASCADE,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO "long_term" (
    "id",
    "owner_id",
    "client_id",
    "phone_number",
    "day",
    "time",
    "complex_id"
) VALUES (
    '98ca73bb-2fd7-4784-a31d-8bb15d528b27',
    '266798451',
    '4f89d7ed-2e00-44f3-aae6-06f9a8b8a3ec',
    '9985673456',
    'Monday',
    ARRAY['10-11', '11-12'], -- replace with actual time values
    '53f02299-662e-4304-af5b-38d2ce8b7d48'
);