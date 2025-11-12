CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('engineer', 'manager', 'executive', 'customer'))
);



CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    deadline TIMESTAMPTZ,
    status INT NOT NULL DEFAULT 0,
    priority INT NOT NULL DEFAULT 3,
    created_by INT REFERENCES users(id)
);

CREATE TABLE defects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    status INT NOT NULL DEFAULT 0,
    priority INT NOT NULL DEFAULT 3,
    created_by INT REFERENCES users(id),
    assigned_to INT REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
