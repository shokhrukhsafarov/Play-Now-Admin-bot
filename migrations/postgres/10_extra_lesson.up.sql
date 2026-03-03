CREATE TABLE IF NOT EXISTS "extra_lesson" (
    "id" UUID PRIMARY KEY NOT NULL,
    "owner_id" VARCHAR NOT NULL,
    "day" day_of_week NOT NULL,
    "time" TEXT[] NOT NULL,
    "complex_id" UUID REFERENCES "complex" ("id") ON DELETE CASCADE,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO "extra_lesson" ("id", "day", "time", "complex_id")
VALUES
    ('fe3776da-92eb-427e-bc76-9bcae6b25277', 'Monday', ARRAY['9-10', '10-11'], '4d36cf5c-e683-4f88-9c50-0b85dca5b1f3'),
    ('37bd842e-84b1-49f4-8d05-13c53f264743', 'Tuesday', ARRAY['13-14', '14-15'], '4d36cf5c-e683-4f88-9c50-0b85dca5b1f3'),
    ('e9eb8094-b60a-4108-a701-269892e72c65', 'Wednesday', ARRAY['17-18', '18-19'], '4d36cf5c-e683-4f88-9c50-0b85dca5b1f3'),
    ('402651b7-f8e0-4951-b3de-13c0458f2786', 'Thursday', ARRAY['16-17', '17-18'], '4d36cf5c-e683-4f88-9c50-0b85dca5b1f3'),
    ('8131d600-1b69-48ad-9163-f146a7813547', 'Friday', ARRAY['14-15', '15-16'], '4d36cf5c-e683-4f88-9c50-0b85dca5b1f3');


INSERT INTO "extra_lesson" ("id", "owner_id", "day", "time", "complex_id")
VALUES
    ('fe3776da-92eb-427e-bc76-9bcae6b25277', '266798451', 'Monday', ARRAY['9-10', '10-11'], '4d36cf5c-e683-4f88-9c50-0b85dca5b1f3'),