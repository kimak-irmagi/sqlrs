-- Parameterized data generator for the "freelance exchange" pilot scenario.
--
-- Variables (declared in ../freelance.prep.s9s.yaml and passed as psql -v):
--   users                 number of users
--   orders_per_user       orders created by each user
--   response_probability  probability that an order receives a response, 0..1
--   seed                  makes the generated data reproducible
--
-- The same variable values always produce the same database; this is what lets
-- sqlrs reuse an already prepared state for equal parameters.

SELECT setseed((:seed % 1000000) / 1000000.0);

CREATE TABLE users (
    id   integer PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE orders (
    id      integer PRIMARY KEY,
    user_id integer NOT NULL REFERENCES users (id),
    title   text NOT NULL,
    budget  numeric(10, 2) NOT NULL
);

CREATE TABLE responses (
    id            serial PRIMARY KEY,
    order_id      integer NOT NULL REFERENCES orders (id),
    freelancer_id integer NOT NULL REFERENCES users (id),
    price         numeric(10, 2) NOT NULL
);

INSERT INTO users (id, name)
SELECT g, 'user-' || g
FROM generate_series(1, :users) AS g;

INSERT INTO orders (id, user_id, title, budget)
SELECT (u - 1) * :orders_per_user + o,
       u,
       'order ' || u || '/' || o,
       round((random() * 1000)::numeric, 2)
FROM generate_series(1, :users) AS u,
     generate_series(1, :orders_per_user) AS o
ORDER BY u, o;

INSERT INTO responses (order_id, freelancer_id, price)
SELECT id,
       1 + floor(random() * :users)::integer,
       round((budget * (0.5 + random()))::numeric, 2)
FROM orders
WHERE random() < :response_probability
ORDER BY id;
