CREATE OR REPLACE FUNCTION obtain_free_time_slots(_date date, _id uuid, currentTime time)
RETURNS text[] AS $$
DECLARE
    fromTime TIME;
    toTime TIME;
    dayOfWeek VARCHAR;

    possible_slots TEXT[];
    reserved_order TEXT[];
    reserved_long_term TEXT[];
    reserved_extra_lesson TEXT[];
BEGIN
    dayOfWeek := TRIM(TO_CHAR(_date, 'Day'));

    SELECT from_time, to_time INTO fromTime, toTime
    FROM "complex"
    WHERE id = _id;

    IF currentTime > fromTime THEN
        fromTime := currentTime;
    END IF;

    SELECT calculate_slots(_id, fromTime) INTO possible_slots;

    -- SLOT FROM ORDER
    SELECT ARRAY_AGG(unnest) INTO reserved_order FROM (
        SELECT unnest(time) FROM "order"
        WHERE date = _date AND complex_id = _id AND status != 'cancelled'
    ) AS time_slots;

    -- SLOT FROM LONG TERM
    SELECT ARRAY_AGG(unnest) INTO reserved_long_term FROM (
        SELECT unnest(time) FROM "long_term"
        WHERE day::VARCHAR = dayOfWeek AND complex_id = _id
    ) AS time_slots;

    -- SLOT FROM EXTRA LESSON
    SELECT ARRAY_AGG(unnest) INTO reserved_extra_lesson FROM (
        SELECT unnest(time) FROM "extra_lesson"
        WHERE day::VARCHAR = dayOfWeek AND complex_id = _id
    ) AS time_slots;

    IF possible_slots IS NOT NULL AND reserved_order IS NOT NULL THEN
        possible_slots := array_diff_ordered(possible_slots, reserved_order::TEXT[]);
    END IF;
    IF possible_slots IS NOT NULL AND reserved_long_term IS NOT NULL THEN
        possible_slots := array_diff_ordered(possible_slots, reserved_long_term::TEXT[]);
    END IF;
    IF possible_slots IS NOT NULL AND reserved_extra_lesson IS NOT NULL THEN
        possible_slots := array_diff_ordered(possible_slots, reserved_extra_lesson::TEXT[]);
    END IF;
    RETURN possible_slots;
END;
$$ LANGUAGE plpgsql;   