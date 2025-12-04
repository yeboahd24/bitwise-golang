CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    permission_mask BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role_id INT REFERENCES roles(id),
    feature_mask BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Insert default roles
INSERT INTO roles (name, permission_mask) VALUES 
    ('admin', 127),  -- All permissions (1111111 in binary)
    ('user', 8),     -- Only PERM_VIEW_REPORTS (1000 in binary)
    ('editor', 15);  -- CREATE, EDIT, DELETE, VIEW (1111 in binary)