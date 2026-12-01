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

INSERT INTO permissions (id, name, display_name, resource, action)
SELECT gen_random_uuid(), v.name, v.display_name, 'family', v.action
FROM (VALUES
    ('list_any_family', 'List Any Family', 'list_any')
) AS v(name, display_name, action)
ON CONFLICT (name) WHERE deleted_at IS NULL DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.resource = 'family' AND p.action = 'list_any'
WHERE r.name IN ('admin', 'superadmin')
ON CONFLICT DO NOTHING;
