ALTER TABLE products
    ADD COLUMN category_id INTEGER NOT NULL DEFAULT 1;

ALTER TABLE products
    ADD CONSTRAINT fk_products_category
        FOREIGN KEY (category_id) REFERENCES categories (id);