DELETE FROM users
WHERE login = 'admin'
  AND name = 'Первый администратор'
  AND role_id = (
      SELECT id FROM roles WHERE name = 'Администратор системы'
  );
