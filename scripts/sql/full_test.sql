CREATE DATABASE testdb;

CREATE RELATION users (name text, age integer, active bool);
CREATE RELATION products (name text, price integer);

d
dt users
dt products

INSERT INTO users (name, age, active) VALUES (Alex, 21, true);
INSERT INTO users (age, name) VALUES (25, John);
INSERT INTO users (name) VALUES (Mike);