CREATE TABLE products
(
    id         UUID           NOT NULL PRIMARY KEY,
    name       TEXT           NOT NULL,
    price      NUMERIC(10, 2) NOT NULL,
    created_at TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);
