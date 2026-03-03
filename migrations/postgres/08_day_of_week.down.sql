DO $$ 
BEGIN
    IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'day_of_week') THEN
        DROP TYPE day_of_week;
    END IF;
END $$;
