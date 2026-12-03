CREATE TABLE membership_plans (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    amount INT NOT NULL CHECK (amount >= 0),
    currency TEXT NOT NULL DEFAULT 'AOA',
    billing_day INT NOT NULL CHECK (billing_day BETWEEN 1 AND 31),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_membership_plans_academy_id ON membership_plans (academy_id);

CREATE TABLE athlete_memberships (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    athlete_id TEXT NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    plan_id TEXT REFERENCES membership_plans(id) ON DELETE SET NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'paused', 'cancelled')),
    started_at DATE NOT NULL,
    ended_at DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_athlete_memberships_athlete_id ON athlete_memberships (athlete_id);

CREATE TABLE membership_charges (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    athlete_id TEXT NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    membership_id TEXT REFERENCES athlete_memberships(id) ON DELETE SET NULL,
    charge_type TEXT NOT NULL DEFAULT 'monthly' CHECK (charge_type IN ('enrollment', 'monthly')),
    reference_month DATE NOT NULL,
    amount INT NOT NULL CHECK (amount >= 0),
    currency TEXT NOT NULL DEFAULT 'AOA',
    status TEXT NOT NULL CHECK (status IN ('paid', 'due_soon', 'overdue', 'cancelled')),
    due_date DATE NOT NULL,
    paid_at TIMESTAMPTZ,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (athlete_id, reference_month, charge_type)
);

CREATE INDEX idx_membership_charges_academy_status ON membership_charges (academy_id, status);

CREATE TABLE payments (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    charge_id TEXT NOT NULL REFERENCES membership_charges(id) ON DELETE CASCADE,
    athlete_id TEXT NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    amount INT NOT NULL CHECK (amount >= 0),
    currency TEXT NOT NULL DEFAULT 'AOA',
    method TEXT NOT NULL CHECK (method IN ('bank_transfer', 'cash', 'tpa', 'reference')),
    reference TEXT,
    status TEXT NOT NULL CHECK (status IN ('paid', 'scheduled', 'failed', 'voided')),
    paid_at TIMESTAMPTZ,
    proof_file_name TEXT,
    proof_file_path TEXT,
    proof_mime_type TEXT,
    proof_file_size BIGINT,
    registered_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_academy_status ON payments (academy_id, status);

CREATE TABLE graduation_records (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    athlete_id TEXT NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    awarded_by_instructor_id TEXT REFERENCES instructors(id) ON DELETE SET NULL,
    award_type TEXT NOT NULL CHECK (award_type IN ('faixa', 'grau')),
    belt TEXT NOT NULL,
    degree INT NOT NULL CHECK (degree >= 0),
    professor_name_snapshot TEXT NOT NULL,
    academy_name_snapshot TEXT NOT NULL,
    awarded_at DATE NOT NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_graduation_records_athlete_id ON graduation_records (athlete_id);

CREATE TABLE athlete_documents (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    athlete_id TEXT NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    doc_type TEXT NOT NULL CHECK (doc_type IN ('enrollment_proof', 'payment_proof', 'national_id')),
    file_name TEXT NOT NULL,
    file_path TEXT NOT NULL,
    mime_type TEXT NOT NULL DEFAULT 'application/pdf',
    file_size BIGINT NOT NULL DEFAULT 0,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_athlete_documents_athlete_id ON athlete_documents (athlete_id);
CREATE INDEX idx_athlete_documents_academy_id ON athlete_documents (academy_id);
