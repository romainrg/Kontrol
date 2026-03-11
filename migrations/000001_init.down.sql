-- 000001_init.down.sql
-- Drop all tables in reverse dependency order

DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS environment_members;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS registries;
DROP TABLE IF EXISTS secrets;
DROP TABLE IF EXISTS networks;
DROP TABLE IF EXISTS volumes;
DROP TABLE IF EXISTS containers;
DROP TABLE IF EXISTS services;
DROP TABLE IF EXISTS stacks;
DROP TABLE IF EXISTS hosts;
DROP TABLE IF EXISTS environments;
