CREATE OR REPLACE FUNCTION calculate_slots(complexId UUID, start_time TIME)
RETURNS TEXT[] AS $$
DECLARE
    fromTime TIME;
    toTime TIME;

    current_hour INTEGER;
    next_day BOOLEAN := FALSE;
    time_slots TEXT[];
BEGIN
    SELECT from_time, to_time INTO fromTime, toTime
    FROM complex
    WHERE id = complexId::UUID;

    IF start_time > fromTime THEN
        fromTime := start_time;
    END IF;

    current_hour := EXTRACT(HOUR FROM fromTime);

    LOOP
        time_slots := array_append(time_slots, 
            lpad((CASE WHEN current_hour = 0 THEN '00' ELSE current_hour END)::VARCHAR, 2, '0') || '-' || 
            lpad((CASE WHEN (current_hour + 1) % 24 = 0 AND next_day THEN '01' 
                       WHEN (current_hour + 1) % 24 = 0 THEN '00' 
                       ELSE (current_hour + 1) % 24 END)::VARCHAR, 2, '0'));

        current_hour := (current_hour + 1) % 24;
        IF current_hour = 0 THEN
            next_day := TRUE;
        END IF;
    
        IF (current_hour = EXTRACT(HOUR FROM toTime) AND next_day) OR (current_hour = EXTRACT(HOUR FROM toTime) AND fromTime != toTime) THEN
            EXIT;
        END IF;
    END LOOP;

    RETURN time_slots;
END;
$$ LANGUAGE plpgsql;
