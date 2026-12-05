CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    phone         TEXT        NOT NULL,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('user', 'courier', 'admin')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS orders (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    courier_id          BIGINT         REFERENCES users(id) ON DELETE SET NULL,
    pickup_address      TEXT           NOT NULL,
    dropoff_address     TEXT           NOT NULL,
    recipient_name      TEXT           NOT NULL,
    recipient_phone     TEXT           NOT NULL,
    package_description TEXT           NOT NULL,
    package_weight_kg   NUMERIC(8, 2)  NOT NULL CHECK (package_weight_kg > 0),
    delivery_fee        NUMERIC(10, 2) NOT NULL CHECK (delivery_fee >= 0),
    delivery_date       DATE           NOT NULL,
    delivery_time_slot  TEXT           NOT NULL CHECK (delivery_time_slot IN ('morning', 'afternoon', 'evening')),
    status              TEXT           NOT NULL DEFAULT 'pending' CHECK (status IN
                            ('pending', 'assigned', 'accepted', 'picked_up', 'in_transit', 'delivered', 'cancelled')),
    created_at          TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ    NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_courier_id ON orders(courier_id);

CREATE TABLE IF NOT EXISTS order_status_history (
    id         BIGSERIAL PRIMARY KEY,
    order_id   BIGINT      NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status     TEXT        NOT NULL,
    changed_by BIGINT      REFERENCES users(id) ON DELETE SET NULL,
    note       TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_history_order_id ON order_status_history(order_id);
