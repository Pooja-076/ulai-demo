CREATE TABLE IF NOT EXISTS products (position integer PRIMARY KEY, sku text NOT NULL UNIQUE, name text NOT NULL, price_cents integer NOT NULL, stock integer NOT NULL);
INSERT INTO products (position, sku, name, price_cents, stock) VALUES (1, 'sku-apple', 'Apple', 120, 10);
INSERT INTO products (position, sku, name, price_cents, stock) VALUES (2, 'sku-pear', 'Pear', 150, 0);
INSERT INTO products (position, sku, name, price_cents, stock) VALUES (3, 'sku-melon', 'Melon', 400, 3);
