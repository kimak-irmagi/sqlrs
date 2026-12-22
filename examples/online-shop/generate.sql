BEGIN;

CREATE TABLE users (
    user_id integer PRIMARY KEY,
    email text NOT NULL UNIQUE,
    city text NOT NULL
);

COPY users (user_id, email, city)
FROM :'seed_file'
WITH (FORMAT csv, HEADER true);

CREATE TABLE orders (
    user_id integer NOT NULL REFERENCES users (user_id),
    order_no integer NOT NULL,
    order_reference text NOT NULL UNIQUE,
    ordered_on date NOT NULL,
    total_cents integer NOT NULL CHECK (total_cents > 0),
    status text NOT NULL CHECK (status IN ('placed', 'shipped', 'cancelled')),
    PRIMARY KEY (user_id, order_no)
);

-- A fixed seed and user/order keys give repeatable test data.
WITH order_samples AS (
    SELECT u.user_id, n.order_no,
           hashtextextended(u.user_id::text || ':' || n.order_no::text, :'seed'::bigint)
               & 2147483647 AS sample
    FROM users AS u
    CROSS JOIN LATERAL generate_series(
        1,
        CASE WHEN :'order_distribution' = 'skewed' AND u.user_id % 3 <> 0
             THEN :'orders_per_user'::integer / 3
             ELSE :'orders_per_user'::integer
        END
    ) AS n(order_no)
)
INSERT INTO orders (user_id, order_no, order_reference, ordered_on, total_cents, status)
SELECT user_id,
       order_no,
       :'order_prefix' || '-' || user_id || '-' || order_no,
       DATE '2025-01-01' + (sample % 90)::integer,
       (1000 + sample % 19000)::integer,
       CASE
           WHEN sample % 10000 < :'cancellation_rate'::numeric * 10000 THEN 'cancelled'
           WHEN sample % 10 < 7 THEN 'shipped'
           ELSE 'placed'
       END
FROM order_samples;

\if :create_city_index
CREATE INDEX users_city_idx ON users (city);
\endif

COMMIT;
