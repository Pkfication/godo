-- Initialize the database
-- This file is used by docker-compose to initialize the PostgreSQL database

-- Create the database if it doesn't exist
-- Note: This is handled by POSTGRES_DB environment variable in docker-compose.yml

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
