CREATE TABLE instructors (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    photo_url TEXT,
    phone TEXT,
    birth_date DATE,
    national_id_number TEXT,
    address TEXT,
    status TEXT NOT NULL CHECK (status IN ('active', 'traveling', 'inactive')),
    belt TEXT NOT NULL,
    degree INT NOT NULL DEFAULT 0 CHECK (degree >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_instructors_academy_id ON instructors (academy_id);
CREATE UNIQUE INDEX idx_instructors_academy_user ON instructors (academy_id, user_id) WHERE user_id IS NOT NULL;
CREATE UNIQUE INDEX idx_instructors_user_id ON instructors (user_id) WHERE user_id IS NOT NULL;

CREATE TABLE instructor_locations (
    instructor_id TEXT NOT NULL REFERENCES instructors(id) ON DELETE CASCADE,
    location_id TEXT NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    PRIMARY KEY (instructor_id, location_id)
);

CREATE TABLE athletes (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    primary_location_id TEXT REFERENCES locations(id) ON DELETE SET NULL,
    responsible_instructor_id TEXT REFERENCES instructors(id) ON DELETE SET NULL,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    photo_url TEXT,
    status TEXT NOT NULL CHECK (status IN ('active', 'paused', 'inactive')),
    badge TEXT NOT NULL CHECK (badge IN ('student', 'professor', 'master')),
    belt TEXT NOT NULL,
    degree INT NOT NULL DEFAULT 0 CHECK (degree >= 0),
    birth_date DATE,
    joined_at DATE NOT NULL,
    weight_kg NUMERIC(5,2),
    height_cm INT,
    email TEXT,
    phone TEXT,
    guardian_name TEXT,
    national_id_number TEXT,
    address TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (academy_id, code)
);

CREATE INDEX idx_athletes_academy_id ON athletes (academy_id);
CREATE INDEX idx_athletes_primary_location_id ON athletes (primary_location_id);
CREATE UNIQUE INDEX idx_athletes_academy_user ON athletes (academy_id, user_id) WHERE user_id IS NOT NULL;
CREATE UNIQUE INDEX idx_athletes_user_id ON athletes (user_id) WHERE user_id IS NOT NULL;

CREATE TABLE athlete_instructors (
    athlete_id TEXT NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    instructor_id TEXT NOT NULL REFERENCES instructors(id) ON DELETE CASCADE,
    relationship_type TEXT NOT NULL CHECK (relationship_type IN ('responsible', 'assistant')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (athlete_id, instructor_id, relationship_type)
);
