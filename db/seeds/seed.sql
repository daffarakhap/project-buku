-- Seed data for users
INSERT INTO users (username, password, created_by)
VALUES
('admin', '$2a$10$w7UQ2I2aL9cYxZQH7dZCBej1JDP/2WZpWcB3RMh3WnPf5E5M5mIzu', 'system'); 
-- password: admin123 (bcrypt)

-- Seed data for categories
INSERT INTO categories (name, created_by)
VALUES
('Fiksi', 'admin'),
('Teknologi', 'admin'),
('Sejarah', 'admin'),
('Sains', 'admin');

-- Seed data for books
INSERT INTO books (title, description, image_url, release_year, price, total_page, thickness, category_id, created_by)
VALUES
('Pemrograman Go Lang', 'Belajar dasar-dasar Go', 'https://example.com/go.jpg', 2022, 150000, 250, 'tebal', 2, 'admin'),
('Sejarah Nusantara', 'Perjalanan sejarah Indonesia', 'https://example.com/history.jpg', 2019, 120000, 90, 'tipis', 3, 'admin'),
('Fisika Modern', 'Konsep-konsep fisika terbaru', 'https://example.com/physics.jpg', 2021, 200000, 350, 'tebal', 4, 'admin'),
('Novel Cinta', 'Kisah romansa remaja', 'https://example.com/novel.jpg', 2020, 80000, 120, 'tebal', 1, 'admin');
-- Seed data for users
INSERT INTO users (username, password, created_by)
VALUES
('admin', '$2a$10$w7UQ2I2aL9cYxZQH7dZCBej1JDP/2WZpWcB3RMh3WnPf5E5M5mIzu', 'system'); 
-- password: admin123 (bcrypt)

-- Seed data for categories
INSERT INTO categories (name, created_by)
VALUES
('Fiksi', 'admin'),
('Teknologi', 'admin'),
('Sejarah', 'admin'),
('Sains', 'admin');

-- Seed data for books
INSERT INTO books (title, description, image_url, release_year, price, total_page, thickness, category_id, created_by)
VALUES
('Pemrograman Go Lang', 'Belajar dasar-dasar Go', 'https://example.com/go.jpg', 2022, 150000, 250, 'tebal', 2, 'admin'),
('Sejarah Nusantara', 'Perjalanan sejarah Indonesia', 'https://example.com/history.jpg', 2019, 120000, 90, 'tipis', 3, 'admin'),
('Fisika Modern', 'Konsep-konsep fisika terbaru', 'https://example.com/physics.jpg', 2021, 200000, 350, 'tebal', 4, 'admin'),
('Novel Cinta', 'Kisah romansa remaja', 'https://example.com/novel.jpg', 2020, 80000, 120, 'tebal', 1, 'admin');
