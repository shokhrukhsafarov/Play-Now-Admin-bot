CREATE OR REPLACE FUNCTION calculate_order_price()
RETURNS TRIGGER AS $$
DECLARE
    complex_price numeric;
    total_price numeric;
BEGIN
    SELECT cost INTO complex_price FROM complex WHERE id = NEW.complex_id;

    total_price := complex_price * array_length(NEW.time, 1);

    NEW.price := total_price;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER before_insert_order
BEFORE INSERT ON "order"
FOR EACH ROW
EXECUTE FUNCTION calculate_order_price();