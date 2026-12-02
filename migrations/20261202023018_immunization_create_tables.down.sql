DROP TABLE immunization_records;
DROP TABLE immunization_child_series;
DROP TABLE immunization_combination_components;
DROP TABLE immunization_combinations;
DROP TABLE immunization_doses;
DROP TABLE immunization_series;
DROP TABLE immunization_vaccines;
DROP TABLE immunization_schedules;
DROP TABLE immunization_units;

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions
    WHERE name = 'list_any_immunization' AND resource = 'immunization' AND action = 'list_any'
);

DELETE FROM permissions
WHERE name = 'list_any_immunization' AND resource = 'immunization' AND action = 'list_any';
