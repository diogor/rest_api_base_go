-- Create user table
CREATE TABLE IF NOT EXISTS "user" (
    id UUID PRIMARY KEY,
    phone_number VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255),
    password VARCHAR(255) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT FALSE
);

-- Create user_refresh_token table
CREATE TABLE IF NOT EXISTS user_refresh_token (
    id SERIAL PRIMARY KEY,
    token VARCHAR(255) NOT NULL,
    user_id UUID REFERENCES "user"(id) ON DELETE CASCADE ON UPDATE CASCADE
);

-- Create index on user_id for user_refresh_token
CREATE INDEX IF NOT EXISTS idx_user_refresh_token_user_id ON user_refresh_token(user_id);