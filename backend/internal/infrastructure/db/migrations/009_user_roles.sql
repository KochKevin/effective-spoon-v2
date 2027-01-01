-- +goose Up
-- +goose StatementBegin

ALTER TABLE users ADD COLUMN role text NOT NULL DEFAULT 'user';


-- Set all users to the user role
UPDATE users SET role = "user";
-- Set this user to admin for testing
UPDATE users SET role = "admin" WHERE users.id = '00000000-0000-0000-0000-000000000001';
-- +goose StatementEnd