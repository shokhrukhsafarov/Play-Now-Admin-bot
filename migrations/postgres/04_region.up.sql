CREATE TABLE if not exists "regions" (
  "id" UUID PRIMARY KEY NOT NULL,
  "name" VARCHAR(60),
  "name_uz" VARCHAR(60),
  "name_ru" VARCHAR(60),
  "created_at" timestamp DEFAULT (CURRENT_TIMESTAMP),
  "updated_at" timestamp DEFAULT (CURRENT_TIMESTAMP)
);

INSERT INTO "regions" (id, name, created_at, updated_at, name_uz, name_ru)
VALUES
('11db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'bektemir', '2023-10-29 14:56:44.345176', '2023-10-29 14:56:44.345176', 'Bektemir', 'Бектемирский'),
('21db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'mirobod', '2023-10-29 14:56:44.483982', '2023-10-29 14:56:44.483982', 'Mirobod', 'Мирабадский'),
('31db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'mirzo ulugbek', '2023-10-29 14:56:44.586159', '2023-10-29 14:56:44.586159', 'Mirzo Ulug‘bek', 'Мирзо-Улугбекский'),
('41db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'sergeli', '2023-10-29 14:56:44.688476', '2023-10-29 14:56:44.688476', 'Sergeli', 'Сергелийский'),
('51db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'olmazor', '2023-10-29 14:56:44.790683', '2023-10-29 14:56:44.790683', 'Olmazor', 'Олмазорский'),
('61db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'uchtepa', '2023-10-29 14:56:44.893011', '2023-10-29 14:56:44.893011', 'Uchtepa', 'Учтепинский'),
('71db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'shayxontohur', '2023-10-29 14:56:44.99613', '2023-10-29 14:56:44.99613', 'Shayxontohur', 'Шайхонтохурский'),
('81db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'yashnobod', '2023-10-29 14:56:45.101527', '2023-10-29 14:56:45.101527', 'Yashnobod', 'Яшнободский'),
('91db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'chilonzor', '2023-10-29 14:56:45.30268', '2023-10-29 14:56:45.30268', 'Chilonzor', 'Чиланзарский'),
('01db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'yunusobod', '2023-10-29 14:56:45.40547', '2023-10-29 14:56:45.40547', 'Yunusobod', 'Юнусабадский'),
('02db9fc5-d0b1-4efa-9b2f-6703ef83a266', 'yakkasaroy', '2023-10-29 14:56:45.507863', '2023-10-29 14:56:45.507863', 'Yakkasaroy', 'Яккасарайский');
