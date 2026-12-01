CREATE TABLE IF NOT EXISTS children (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id UUID NOT NULL REFERENCES families(id) ON DELETE CASCADE,
    name VARCHAR(80) NOT NULL,
    birth_date DATE NOT NULL,
    sex CHAR(1) NOT NULL CHECK (sex IN ('F', 'M'))
);
CREATE INDEX IF NOT EXISTS children_family ON children (family_id, id);

INSERT INTO permissions (id, name, display_name, resource, action)
SELECT gen_random_uuid(), v.name, v.display_name, 'child', v.action
FROM (VALUES
    ('list_any_child', 'List Any Child', 'list_any')
) AS v(name, display_name, action)
ON CONFLICT (name) WHERE deleted_at IS NULL DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.resource = 'child' AND p.action = 'list_any'
WHERE r.name IN ('admin', 'superadmin')
ON CONFLICT DO NOTHING;
