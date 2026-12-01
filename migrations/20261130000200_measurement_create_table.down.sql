DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE resource = 'measurement'
);

DELETE FROM permissions WHERE resource = 'measurement';

DROP TABLE IF EXISTS growth_measurements;
