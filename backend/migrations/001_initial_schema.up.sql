CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id BIGINT UNIQUE NOT NULL,
    product_code VARCHAR(255) UNIQUE NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    product_image VARCHAR(500),
    created_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_user UUID,
    is_favourite BOOLEAN DEFAULT FALSE,
    active BOOLEAN DEFAULT TRUE,
    hsn_code VARCHAR(100),
    total_stock NUMERIC(20,8) DEFAULT 0
);

CREATE INDEX idx_products_product_code ON products(product_code);

CREATE TABLE IF NOT EXISTS variants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    CONSTRAINT fk_variants_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
);

CREATE INDEX idx_variants_product_id ON variants(product_id);

CREATE TABLE IF NOT EXISTS variant_options (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    variant_id UUID NOT NULL,
    value VARCHAR(255) NOT NULL,
    CONSTRAINT fk_variant_options_variant FOREIGN KEY (variant_id) REFERENCES variants(id) ON DELETE CASCADE
);

CREATE INDEX idx_variant_options_variant_id ON variant_options(variant_id);

CREATE TABLE IF NOT EXISTS sub_variants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL,
    sku VARCHAR(255) NOT NULL UNIQUE,
    stock NUMERIC(20,8) DEFAULT 0,
    CONSTRAINT fk_sub_variants_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
);

CREATE INDEX idx_sub_variants_product_id ON sub_variants(product_id);
CREATE INDEX idx_sub_variants_sku ON sub_variants(sku);

CREATE TABLE IF NOT EXISTS stock_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL,
    sub_variant_id UUID NOT NULL,
    quantity NUMERIC(20,8) NOT NULL,
    transaction_type VARCHAR(50) NOT NULL CHECK (transaction_type IN ('STOCK_IN', 'STOCK_OUT')),
    transaction_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_stock_transactions_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
    CONSTRAINT fk_stock_transactions_sub_variant FOREIGN KEY (sub_variant_id) REFERENCES sub_variants(id) ON DELETE CASCADE
);

CREATE INDEX idx_stock_transactions_product_id ON stock_transactions(product_id);
CREATE INDEX idx_stock_transactions_sub_variant_id ON stock_transactions(sub_variant_id);
CREATE INDEX idx_stock_transactions_date ON stock_transactions(transaction_date);

CREATE SEQUENCE IF NOT EXISTS products_product_id_seq START WITH 1;
