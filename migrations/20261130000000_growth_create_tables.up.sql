CREATE TABLE IF NOT EXISTS families (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(80) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS family_members (
    family_id UUID NOT NULL REFERENCES families(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    role VARCHAR(10) NOT NULL CHECK (role IN ('owner', 'member')),
    PRIMARY KEY (family_id, user_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS family_members_one_owner ON family_members (family_id) WHERE role = 'owner';
CREATE INDEX IF NOT EXISTS family_members_user ON family_members (user_id, family_id);

CREATE TABLE IF NOT EXISTS family_invitations (
    token_hash CHAR(64) PRIMARY KEY,
    family_id UUID NOT NULL REFERENCES families(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS children (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id UUID NOT NULL REFERENCES families(id) ON DELETE CASCADE,
    name VARCHAR(80) NOT NULL,
    birth_date DATE NOT NULL,
    sex CHAR(1) NOT NULL CHECK (sex IN ('F', 'M'))
);
CREATE INDEX IF NOT EXISTS children_family ON children (family_id, id);

CREATE TABLE IF NOT EXISTS growth_measurements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    child_id UUID NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    measured_on DATE NOT NULL,
    weight_kg NUMERIC(5, 2) CHECK (weight_kg > 0 AND weight_kg <= 60),
    length_cm NUMERIC(5, 2) CHECK (length_cm > 0 AND length_cm <= 150),
    head_cm NUMERIC(5, 2) CHECK (head_cm > 0 AND head_cm <= 100),
    created_by UUID NOT NULL REFERENCES users(id),
    updated_by UUID NOT NULL REFERENCES users(id),
    CHECK (num_nonnulls(weight_kg, length_cm, head_cm) > 0)
);
CREATE INDEX IF NOT EXISTS growth_measurements_child_date ON growth_measurements (child_id, measured_on, id);

CREATE TABLE IF NOT EXISTS milestone_observations (
    child_id UUID NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    milestone_id VARCHAR(48) NOT NULL,
    status VARCHAR(16) NOT NULL CHECK (status IN ('seen', 'not_seen', 'unobserved')),
    created_by UUID NOT NULL REFERENCES users(id),
    updated_by UUID NOT NULL REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (child_id, milestone_id)
);
