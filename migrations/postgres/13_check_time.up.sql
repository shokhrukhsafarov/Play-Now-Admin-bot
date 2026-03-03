CREATE OR REPLACE FUNCTION check_schedule(day_of_week TEXT, time_slots TEXT[], complexId UUID)
RETURNS BOOLEAN AS $$
DECLARE
    not_available BOOLEAN := FALSE;
    today_date DATE;

    target_dow INTEGER;
    current_dow INTEGER;
    days_until_next INTEGER;
BEGIN
    SELECT EXISTS (
        SELECT 1 FROM "long_term"
            WHERE day::VARCHAR = check_schedule.day_of_week 
            AND time && check_schedule.time_slots 
            AND complex_id = check_schedule.complexId
    ) INTO not_available;

    IF not_available THEN
        RETURN TRUE;
    END IF;

    SELECT EXISTS (
        SELECT 1 FROM "extra_lesson"
            WHERE day::VARCHAR = check_schedule.day_of_week 
            AND time && check_schedule.time_slots 
            AND complex_id = check_schedule.complexId
    ) INTO not_available;

    IF not_available THEN
        RETURN TRUE;
    END IF;

    SELECT EXTRACT(ISODOW FROM current_date) INTO current_dow;
        SELECT CASE
            WHEN day_of_week = 'Monday' THEN 1
            WHEN day_of_week = 'Tuesday' THEN 2
            WHEN day_of_week = 'Wednesday' THEN 3
            WHEN day_of_week = 'Thursday' THEN 4
            WHEN day_of_week = 'Friday' THEN 5
            WHEN day_of_week = 'Saturday' THEN 6
            WHEN day_of_week = 'Sunday' THEN 7
    END INTO target_dow;

    IF current_dow <= target_dow THEN
        days_until_next := target_dow - current_dow;
    ELSE
        days_until_next := 7 - (current_dow - target_dow);
    END IF;

    SELECT current_date + days_until_next * interval '1 day' INTO today_date;

    FOR i IN 0..3 LOOP
        SELECT current_date + (days_until_next + i * 7) * interval '1 day' INTO today_date;

        SELECT EXISTS (
            SELECT 1 FROM "order" 
            WHERE date = today_date AND status != 'cancelled'
            AND time && check_schedule.time_slots
            AND complex_id = check_schedule.complexId
        ) INTO not_available;

        IF not_available THEN
            RETURN TRUE;
        END IF;
    END LOOP;

    RETURN FALSE;
END; $$ LANGUAGE plpgsql;
