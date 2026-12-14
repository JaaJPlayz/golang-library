-- Library members.
-- Loans keep a snapshot of member_name/member_email so circulation history is
-- preserved independently of the current member record.

CREATE TABLE IF NOT EXISTS members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    phone TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS members_email_key ON members (lower(email));
CREATE INDEX IF NOT EXISTS members_name_idx ON members (lower(name));
