-- Seed data for devsoc-backend-26 database
-- This script inserts sample records into all tables

-- First, insert teams (no foreign key dependencies)
INSERT INTO teams (id, name, team_size, round_qualified, code, is_banned, total_score) VALUES
('550e8400-e29b-41d4-a716-446655440000', 'Team Alpha', 3, 2, 'ALPHA1', false, 85),
('550e8400-e29b-41d4-a716-446655440001', 'Team Beta', 4, 1, 'BETA01', false, 72),
('550e8400-e29b-41d4-a716-446655440002', 'Team Gamma', 2, 3, 'GAMMA2', false, 95),
('550e8400-e29b-41d4-a716-446655440003', 'Team Delta', 3, 1, 'DELTA3', false, 68),
('550e8400-e29b-41d4-a716-446655440004', 'Team Epsilon', 4, 2, 'EPSIL4', false, 80)
ON CONFLICT (id) DO NOTHING;

-- Insert users (depends on teams)
INSERT INTO users (id, team_id, name, email, phone_no, reg_no, gender, hostel_block, room_no, github_profile, role, is_leader, is_verified, is_banned, is_profile_complete) VALUES
('660e8400-e29b-41d4-a716-446655440000', '550e8400-e29b-41d4-a716-446655440000', 'John Doe', 'john.doe@vitstudent.ac.in', '9876543210', '23BCE1001', 'M', 'A', 101, 'https://github.com/johndoe', 'participant', true, true, false, true),
('660e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000', 'Jane Smith', 'jane.smith@vitstudent.ac.in', '9876543211', '23BCE1002', 'F', 'B', 205, 'https://github.com/janesmith', 'participant', false, true, false, true),
('660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440000', 'Bob Johnson', 'bob.johnson@vitstudent.ac.in', '9876543212', '23BCE1003', 'M', 'C', 310, 'https://github.com/bobjohnson', 'participant', false, true, false, true),
('660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440001', 'Alice Williams', 'alice.williams@vitstudent.ac.in', '9876543213', '23BCE1004', 'F', 'A', 102, 'https://github.com/alicewilliams', 'participant', true, true, false, true),
('660e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440001', 'Charlie Brown', 'charlie.brown@vitstudent.ac.in', '9876543214', '23BCE1005', 'M', 'D', 415, 'https://github.com/charliebrown', 'participant', false, true, false, true),
('660e8400-e29b-41d4-a716-446655440005', '550e8400-e29b-41d4-a716-446655440002', 'Diana Prince', 'diana.prince@vitstudent.ac.in', '9876543215', '23BCE1006', 'F', 'B', 206, 'https://github.com/dianaprince', 'participant', true, true, false, true),
('660e8400-e29b-41d4-a716-446655440006', '550e8400-e29b-41d4-a716-446655440002', 'Eve Adams', 'eve.adams@vitstudent.ac.in', '9876543216', '23BCE1007', 'F', 'C', 311, 'https://github.com/eveadams', 'participant', false, true, false, true),
('660e8400-e29b-41d4-a716-446655440007', '550e8400-e29b-41d4-a716-446655440003', 'Frank Miller', 'frank.miller@vitstudent.ac.in', '9876543217', '23BCE1008', 'M', 'A', 103, 'https://github.com/frankmiller', 'participant', true, true, false, true),
('660e8400-e29b-41d4-a716-446655440008', '550e8400-e29b-41d4-a716-446655440003', 'Grace Lee', 'grace.lee@vitstudent.ac.in', '9876543218', '23BCE1009', 'F', 'D', 416, 'https://github.com/gracelee', 'participant', false, true, false, true),
('660e8400-e29b-41d4-a716-446655440009', '550e8400-e29b-41d4-a716-446655440004', 'Henry Taylor', 'henry.taylor@vitstudent.ac.in', '9876543219', '23BCE1010', 'M', 'B', 207, 'https://github.com/henrytaylor', 'participant', true, true, false, true)
ON CONFLICT (email) DO NOTHING;

-- Insert ideas (depends on teams)
INSERT INTO ideas (id, title, description, track, team_id, is_selected) VALUES
('770e8400-e29b-41d4-a716-446655440000', 'AI-Powered Learning Platform', 'An intelligent learning platform that adapts to student learning patterns using machine learning', 'AI/ML', '550e8400-e29b-41d4-a716-446655440000', true),
('770e8400-e29b-41d4-a716-446655440001', 'Blockchain Voting System', 'A secure and transparent voting system using blockchain technology', 'Blockchain', '550e8400-e29b-41d4-a716-446655440001', false),
('770e8400-e29b-41d4-a716-446655440002', 'Smart Health Monitor', 'IoT-based health monitoring system with real-time alerts', 'IoT', '550e8400-e29b-41d4-a716-446655440002', true),
('770e8400-e29b-41d4-a716-446655440003', 'E-Commerce Analytics Dashboard', 'Comprehensive analytics dashboard for e-commerce businesses', 'Web Dev', '550e8400-e29b-41d4-a716-446655440003', false),
('770e8400-e29b-41d4-a716-446655440004', 'AR Shopping Experience', 'Augmented reality app for virtual product try-ons', 'AR/VR', '550e8400-e29b-41d4-a716-446655440004', true)
ON CONFLICT (id) DO NOTHING;

-- Insert submissions (depends on teams)
INSERT INTO submission (id, title, description, track, github_link, figma_link, other_link, team_id) VALUES
('880e8400-e29b-41d4-a716-446655440000', 'AI Learning Platform - Final Submission', 'Complete implementation of AI-powered learning platform with ML models', 'AI/ML', 'https://github.com/teamalpha/ai-learning', 'https://figma.com/file/alpha', 'https://demo.teamalpha.com', '550e8400-e29b-41d4-a716-446655440000'),
('880e8400-e29b-41d4-a716-446655440001', 'Blockchain Voting - Submission', 'Secure voting system implementation', 'Blockchain', 'https://github.com/teambeta/voting', 'https://figma.com/file/beta', '', '550e8400-e29b-41d4-a716-446655440001'),
('880e8400-e29b-41d4-a716-446655440002', 'Smart Health Monitor - Demo', 'IoT health monitoring system with mobile app', 'IoT', 'https://github.com/teamgamma/healthmonitor', 'https://figma.com/file/gamma', 'https://healthmonitor.demo.com', '550e8400-e29b-41d4-a716-446655440002'),
('880e8400-e29b-41d4-a716-446655440003', 'E-Commerce Analytics - V1', 'Analytics dashboard with real-time metrics', 'Web Dev', 'https://github.com/teamdelta/analytics', 'https://figma.com/file/delta', '', '550e8400-e29b-41d4-a716-446655440003'),
('880e8400-e29b-41d4-a716-446655440004', 'AR Shopping App', 'Augmented reality shopping experience', 'AR/VR', 'https://github.com/teamepsilon/ar-shopping', 'https://figma.com/file/epsilon', 'https://ar-shopping.app', '550e8400-e29b-41d4-a716-446655440004')
ON CONFLICT (id) DO NOTHING;

-- Insert scores (depends on teams)
INSERT INTO score (id, team_id, team_name, design, implementation, presentation, round, panel) VALUES
('990e8400-e29b-41d4-a716-446655440000', '550e8400-e29b-41d4-a716-446655440000', 'Team Alpha', 28, 30, 27, 1, '{"panel": "Panel A", "judges": ["Judge1", "Judge2"]}'::json),
('990e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000', 'Team Alpha', 29, 31, 28, 2, '{"panel": "Panel B", "judges": ["Judge3", "Judge4"]}'::json),
('990e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440001', 'Team Beta', 24, 25, 23, 1, '{"panel": "Panel A", "judges": ["Judge1", "Judge2"]}'::json),
('990e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002', 'Team Gamma', 32, 33, 30, 1, '{"panel": "Panel C", "judges": ["Judge5", "Judge6"]}'::json),
('990e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440002', 'Team Gamma', 33, 34, 31, 2, '{"panel": "Panel C", "judges": ["Judge5", "Judge6"]}'::json),
('990e8400-e29b-41d4-a716-446655440005', '550e8400-e29b-41d4-a716-446655440002', 'Team Gamma', 34, 35, 32, 3, '{"panel": "Panel C", "judges": ["Judge5", "Judge6"]}'::json),
('990e8400-e29b-41d4-a716-446655440006', '550e8400-e29b-41d4-a716-446655440003', 'Team Delta', 22, 23, 23, 1, '{"panel": "Panel A", "judges": ["Judge1", "Judge2"]}'::json),
('990e8400-e29b-41d4-a716-446655440007', '550e8400-e29b-41d4-a716-446655440004', 'Team Epsilon', 26, 27, 27, 1, '{"panel": "Panel B", "judges": ["Judge3", "Judge4"]}'::json),
('990e8400-e29b-41d4-a716-446655440008', '550e8400-e29b-41d4-a716-446655440004', 'Team Epsilon', 27, 28, 28, 2, '{"panel": "Panel B", "judges": ["Judge3", "Judge4"]}'::json)
ON CONFLICT (id) DO NOTHING;

-- Insert comments (depends on teams and users)
INSERT INTO comment (id, team_id, comment, round, created_by) VALUES
('aa0e8400-e29b-41d4-a716-446655440000', '550e8400-e29b-41d4-a716-446655440000', '{"feedback": "Great presentation! The AI model implementation is solid.", "suggestions": ["Add more data visualization", "Improve UI/UX"]}'::json, 1, 'john.doe@vitstudent.ac.in'),
('aa0e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440000', '{"feedback": "Excellent progress in round 2. Keep it up!", "suggestions": ["Optimize model performance"]}'::json, 2, 'jane.smith@vitstudent.ac.in'),
('aa0e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440001', '{"feedback": "Good blockchain implementation. Security could be enhanced.", "suggestions": ["Add more security features"]}'::json, 1, 'alice.williams@vitstudent.ac.in'),
('aa0e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002', '{"feedback": "Outstanding IoT solution! Very innovative.", "suggestions": []}'::json, 1, 'diana.prince@vitstudent.ac.in'),
('aa0e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440002', '{"feedback": "Round 2: Excellent improvements made.", "suggestions": ["Add mobile notifications"]}'::json, 2, 'eve.adams@vitstudent.ac.in'),
('aa0e8400-e29b-41d4-a716-446655440005', '550e8400-e29b-41d4-a716-446655440002', '{"feedback": "Round 3: Perfect execution! Well done.", "suggestions": []}'::json, 3, 'diana.prince@vitstudent.ac.in')
ON CONFLICT (id) DO NOTHING;

-- Insert logs (depends on users)
INSERT INTO logs (type, method, url, ip_address, user_agent, body, created_by) VALUES
('request', 'GET', '/api/teams', '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)', '{}'::jsonb, '660e8400-e29b-41d4-a716-446655440000'),
('request', 'POST', '/api/auth/login', '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)', '{"email": "john.doe@vitstudent.ac.in"}'::jsonb, '660e8400-e29b-41d4-a716-446655440000'),
('request', 'GET', '/api/ideas', '192.168.1.102', 'Mozilla/5.0 (X11; Linux x86_64)', '{}'::jsonb, '660e8400-e29b-41d4-a716-446655440001'),
('request', 'PUT', '/api/submission', '192.168.1.103', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)', '{"title": "Updated Submission"}'::jsonb, '660e8400-e29b-41d4-a716-446655440003'),
('request', 'GET', '/api/scores', '192.168.1.104', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_0)', '{}'::jsonb, '660e8400-e29b-41d4-a716-446655440005');

-- Insert panels
INSERT INTO panels (panel_no, panel_json) VALUES
(1, '{"name": "Panel A", "judges": ["Judge1", "Judge2"], "teams": ["Team Alpha", "Team Beta", "Team Delta"]}'::jsonb),
(2, '{"name": "Panel B", "judges": ["Judge3", "Judge4"], "teams": ["Team Epsilon"]}'::jsonb),
(3, '{"name": "Panel C", "judges": ["Judge5", "Judge6"], "teams": ["Team Gamma"]}'::jsonb)
ON CONFLICT (panel_no) DO UPDATE SET panel_json = EXCLUDED.panel_json, updated_at = now();

-- Display summary
SELECT 'Teams inserted: ' || COUNT(*) FROM teams;
SELECT 'Users inserted: ' || COUNT(*) FROM users;
SELECT 'Ideas inserted: ' || COUNT(*) FROM ideas;
SELECT 'Submissions inserted: ' || COUNT(*) FROM submission;
SELECT 'Scores inserted: ' || COUNT(*) FROM score;
SELECT 'Comments inserted: ' || COUNT(*) FROM comment;
SELECT 'Logs inserted: ' || COUNT(*) FROM logs;
SELECT 'Panels inserted: ' || COUNT(*) FROM panels;

