DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM roles WHERE name = 'Администратор системы'
    ) THEN
        RAISE EXCEPTION 'administrator role is missing; apply the role seed migration first';
    END IF;
END
$$;

INSERT INTO users (name, login, password_hash, role_id)
SELECT
    'Первый администратор',
    'admin',
    '$2a$12$rKxbR7kje0YgsWHC/DaZie3Rv1Ozbrnm.OsNY5DNppBRAcmIfCePS',
    id
FROM roles
WHERE name = 'Администратор системы'
ON CONFLICT (login) DO NOTHING;
