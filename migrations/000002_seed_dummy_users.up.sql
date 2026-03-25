-- Фиксированные пользователи для /dummyLogin.
-- UUID стабильны — на них ссылаются bookings.user_id.
-- Пароль '$dummy$' — намеренно невалидный bcrypt-хеш,
-- чтобы эти аккаунты нельзя было использовать через /login.
INSERT INTO users (user_id, email, password, role)
VALUES
    ('00000000-0000-0000-0000-000000000001', 'admin@dummy.local', '$dummy$', 'admin'),
    ('00000000-0000-0000-0000-000000000002', 'user@dummy.local',  '$dummy$', 'user')
ON CONFLICT (user_id) DO NOTHING;
