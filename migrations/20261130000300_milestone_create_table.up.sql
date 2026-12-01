CREATE TABLE IF NOT EXISTS milestone_observations (
    child_id UUID NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    milestone_id VARCHAR(48) NOT NULL,
    status VARCHAR(16) NOT NULL CHECK (status IN ('seen', 'not_seen', 'unobserved')),
    created_by UUID NOT NULL REFERENCES users(id),
    updated_by UUID NOT NULL REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (child_id, milestone_id)
);

INSERT INTO permissions (id, name, display_name, resource, action)
SELECT gen_random_uuid(), v.name, v.display_name, 'milestone', v.action
FROM (VALUES
    ('list_any_milestone', 'List Any Milestone', 'list_any')
) AS v(name, display_name, action)
ON CONFLICT (name) WHERE deleted_at IS NULL DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.resource = 'milestone' AND p.action = 'list_any'
WHERE r.name IN ('admin', 'superadmin')
ON CONFLICT DO NOTHING;
