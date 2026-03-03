CREATE OR REPLACE FUNCTION array_diff_ordered(time_slots text[], reserved_slots text[]) 
RETURNS text[] AS $$
DECLARE
  result text[];
  element text;
BEGIN
  result := '{}';
  FOREACH element IN ARRAY time_slots
  LOOP
    IF NOT (element = ANY(reserved_slots)) THEN
      result := result || element;
    END IF;
  END LOOP;
  RETURN result;
END;
$$ LANGUAGE plpgsql;