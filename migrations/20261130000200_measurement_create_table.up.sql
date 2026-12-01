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

INSERT INTO permissions (id, name, display_name, resource, action)
SELECT gen_random_uuid(), v.name, v.display_name, 'measurement', v.action
FROM (VALUES
    ('list_any_measurement', 'List Any Measurement', 'list_any')
) AS v(name, display_name, action)
ON CONFLICT (name) WHERE deleted_at IS NULL DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.resource = 'measurement' AND p.action = 'list_any'
WHERE r.name IN ('admin', 'superadmin')
ON CONFLICT DO NOTHING;
