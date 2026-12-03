CREATE TABLE agenda_events (
    id TEXT PRIMARY KEY,
    academy_id TEXT NOT NULL REFERENCES academies(id) ON DELETE CASCADE,
    location_id TEXT REFERENCES locations(id) ON DELETE SET NULL,
    responsible_instructor_id TEXT REFERENCES instructors(id) ON DELETE SET NULL,
    type TEXT NOT NULL CHECK (type IN ('training', 'competition', 'seminar', 'graduation_exam', 'general_event', 'block')),
    status TEXT NOT NULL CHECK (status IN ('draft', 'scheduled', 'open_for_check_in', 'in_progress', 'awaiting_confirmation', 'finalized', 'cancelled')),
    title TEXT NOT NULL,
    description TEXT,
    category TEXT,
    category_accent TEXT,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    capacity INT CHECK (capacity IS NULL OR capacity > 0),
    training_type TEXT,
    training_level TEXT,
    recurrence_rule TEXT,
    recurrence_label TEXT,
    recurrence_dates TEXT,
    recurrence_parent_id TEXT REFERENCES agenda_events(id) ON DELETE SET NULL,
    recurrence_occurrence_at TIMESTAMPTZ,
    is_recurrence_exception BOOLEAN NOT NULL DEFAULT FALSE,
    recurrence_materialized_until TIMESTAMPTZ,
    external_location_name TEXT,
    external_location_details TEXT,
    published_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    finalized_at TIMESTAMPTZ,
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    updated_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_agenda_events_academy_starts_at ON agenda_events (academy_id, starts_at);
CREATE INDEX idx_agenda_events_status ON agenda_events (status);
CREATE INDEX idx_agenda_events_recurrence_parent ON agenda_events (recurrence_parent_id) WHERE recurrence_parent_id IS NOT NULL;
CREATE UNIQUE INDEX idx_agenda_events_recurrence_occurrence ON agenda_events (recurrence_parent_id, recurrence_occurrence_at) WHERE recurrence_parent_id IS NOT NULL AND recurrence_occurrence_at IS NOT NULL;
CREATE INDEX idx_agenda_events_recurrence_template ON agenda_events (academy_id, recurrence_materialized_until) WHERE recurrence_rule IS NOT NULL AND recurrence_parent_id IS NULL AND deleted_at IS NULL;

CREATE TABLE agenda_event_participants (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL REFERENCES agenda_events(id) ON DELETE CASCADE,
    athlete_id TEXT REFERENCES athletes(id) ON DELETE SET NULL,
    instructor_id TEXT REFERENCES instructors(id) ON DELETE SET NULL,
    role TEXT NOT NULL CHECK (role IN ('athlete', 'professor', 'staff')),
    is_responsible_professor BOOLEAN NOT NULL DEFAULT FALSE,
    eligibility_status TEXT NOT NULL CHECK (eligibility_status IN ('eligible', 'invited', 'enrolled', 'removed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agenda_event_participants_event_id ON agenda_event_participants (event_id);
CREATE UNIQUE INDEX idx_agenda_event_participants_event_athlete ON agenda_event_participants (event_id, athlete_id) WHERE athlete_id IS NOT NULL;
CREATE UNIQUE INDEX idx_agenda_event_participants_event_instructor ON agenda_event_participants (event_id, instructor_id) WHERE instructor_id IS NOT NULL;

CREATE TABLE attendance_records (
    id TEXT PRIMARY KEY,
    event_id TEXT NOT NULL REFERENCES agenda_events(id) ON DELETE CASCADE,
    athlete_id TEXT REFERENCES athletes(id) ON DELETE SET NULL,
    instructor_id TEXT REFERENCES instructors(id) ON DELETE SET NULL,
    role TEXT NOT NULL CHECK (role IN ('athlete', 'professor', 'staff')),
    status TEXT NOT NULL CHECK (status IN ('pending', 'location_validated', 'confirmed', 'missed', 'justified_absence')),
    is_self_request BOOLEAN NOT NULL DEFAULT FALSE,
    pending_marked_at TIMESTAMPTZ,
    location_validated_at TIMESTAMPTZ,
    confirmed_at TIMESTAMPTZ,
    confirmed_by_instructor_id TEXT REFERENCES instructors(id) ON DELETE SET NULL,
    justified_at TIMESTAMPTZ,
    justification_note TEXT,
    last_validated_latitude NUMERIC(10,7),
    last_validated_longitude NUMERIC(10,7),
    distance_meters INT,
    source TEXT NOT NULL CHECK (source IN ('mobile', 'web', 'system')),
    client_mutation_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_attendance_records_event_status ON attendance_records (event_id, status);
CREATE UNIQUE INDEX idx_attendance_records_event_athlete ON attendance_records (event_id, athlete_id) WHERE athlete_id IS NOT NULL;
CREATE UNIQUE INDEX idx_attendance_records_event_instructor ON attendance_records (event_id, instructor_id) WHERE instructor_id IS NOT NULL;
