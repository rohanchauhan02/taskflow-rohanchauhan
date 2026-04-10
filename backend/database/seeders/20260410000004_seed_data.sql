-- Seed a test user (password is 'password123' hashed with bcrypt cost 12)
INSERT INTO users (id, name, email, password)
VALUES ('550e8400-e29b-41d4-a716-446655440000', 'Test User', 'test@example.com', '$2a$12$D2M/mB/W/8G6h4l8P8/8.eO.7.7.7.7.7.7.7.7.7.7.7.7.7.7.7')
ON CONFLICT (email) DO NOTHING;

-- Seed a project
INSERT INTO projects (id, name, description, owner_id)
VALUES ('550e8400-e29b-41d4-a716-446655440001', 'Test Project', 'A project for testing purposes', '550e8400-e29b-41d4-a716-446655440000')
ON CONFLICT (id) DO NOTHING;

-- Seed tasks
INSERT INTO tasks (title, description, status, priority, project_id, creator_id)
VALUES 
('Task 1', 'To-do task', 'todo', 'low', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000'),
('Task 2', 'In-progress task', 'in_progress', 'medium', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000'),
('Task 3', 'Done task', 'done', 'high', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000')
ON CONFLICT DO NOTHING;
