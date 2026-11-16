CREATE UNIQUE INDEX users_email_ci_unique
ON users (LOWER(email));