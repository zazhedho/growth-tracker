DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE resource = 'milestone'
);

DELETE FROM permissions WHERE resource = 'milestone';

DROP TABLE IF EXISTS milestone_observations;
