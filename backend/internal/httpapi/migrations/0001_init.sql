CREATE TABLE event_types (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    duration_minutes INTEGER NOT NULL,
    archived INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE TABLE bookings (
    id TEXT PRIMARY KEY,
    event_type_id TEXT NOT NULL REFERENCES event_types(id),
    start_at TEXT NOT NULL,
    end_at TEXT NOT NULL,
    guest_name TEXT NOT NULL,
    guest_email TEXT NOT NULL,
    guest_comment TEXT,
    created_at TEXT NOT NULL
);

CREATE INDEX idx_bookings_start_at ON bookings(start_at);
CREATE INDEX idx_bookings_guest_email ON bookings(guest_email);
