CREATE INDEX IF NOT EXISTS idx_products_category_price ON products(category_id, price);

CREATE INDEX IF NOT EXISTS idx_categories_code ON categories(code);

CREATE INDEX IF NOT EXISTS idx_products_price ON products(price);