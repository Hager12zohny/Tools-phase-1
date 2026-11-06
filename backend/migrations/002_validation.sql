CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_key ON users (lower(email));

UPDATE users SET phone = '01000000000' WHERE role = 'admin' AND phone = '0000000000';
