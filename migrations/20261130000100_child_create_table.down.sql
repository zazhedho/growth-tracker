DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE resource = 'child'
);

DELETE FROM permissions WHERE resource = 'child';

DROP TABLE IF EXISTS children;
