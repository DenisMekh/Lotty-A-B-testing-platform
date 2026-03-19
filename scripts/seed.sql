-- Seed initial users (one per role).
INSERT INTO users (username, role) VALUES
    ('admin_user', 'admin'),
    ('experimenter_user', 'experimenter'),
    ('approver_user', 'approver'),
    ('viewer_user', 'viewer')
ON CONFLICT (username) DO NOTHING;
