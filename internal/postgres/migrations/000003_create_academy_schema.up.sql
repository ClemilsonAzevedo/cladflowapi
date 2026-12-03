CREATE TABLE academies (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    legal_name TEXT,
    slug TEXT UNIQUE,
    description TEXT,
    email TEXT,
    phone TEXT,
    timezone TEXT NOT NULL DEFAULT 'Africa/Luanda',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    address TEXT,
    city TEXT,
    province TEXT,
    country TEXT NOT NULL DEFAULT 'AO',
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7),
    address_details JSONB,
    opening_hours JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE academy_staff (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('staff', 'master')),
    display_name TEXT NOT NULL,
    phone TEXT,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (academy_id, user_id),
    UNIQUE (user_id)
);

CREATE INDEX idx_academy_staff_academy_id ON academy_staff (academy_id);
CREATE INDEX idx_academy_staff_user_id ON academy_staff (user_id);

CREATE TABLE locations (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('academy', 'event', 'external', 'park')),
    address TEXT NOT NULL,
    city TEXT,
    province TEXT,
    country TEXT NOT NULL DEFAULT 'AO',
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7),
    attendance_radius_meters INT NOT NULL CHECK (attendance_radius_meters BETWEEN 30 AND 5000),
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    address_details JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_locations_academy_id ON locations (academy_id);
CREATE INDEX idx_locations_active ON locations (academy_id, is_active);

CREATE TABLE user_invitations (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    invited_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    target_type TEXT NOT NULL CHECK (target_type IN ('athlete', 'instructor')),
    target_id TEXT NOT NULL,
    email TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    otp_code_hash TEXT NOT NULL DEFAULT '',
    otp_attempts INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL CHECK (status IN ('pending', 'accepted', 'expired', 'revoked')),
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    resent_at TIMESTAMPTZ,
    resend_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_invitations_academy_status ON user_invitations (academy_id, status);
CREATE INDEX idx_user_invitations_user_id ON user_invitations (user_id);
