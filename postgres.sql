--
-- PostgreSQL database dump
--

-- Drop tables if they exist
DROP TABLE IF EXISTS "comment";
DROP TABLE IF EXISTS "article";
DROP TABLE IF EXISTS "setting";
DROP TABLE IF EXISTS "user";
DROP TABLE IF EXISTS "role";

--
-- Table structure for table "roles"
--
CREATE TABLE "role" (
    "id" SERIAL PRIMARY KEY,
    "name" VARCHAR(50) NOT NULL UNIQUE,
    "description" VARCHAR(255),
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

--
-- Table structure for table "users"
--
CREATE TABLE "user" (
    "id" SERIAL PRIMARY KEY,
    "username" VARCHAR(50) NOT NULL UNIQUE,
    "password" VARCHAR(255) NOT NULL, -- In a real app, this should be hashed
    "email" VARCHAR(100) UNIQUE,
    "role_id" INTEGER REFERENCES "role"("id"),
    "is_active" BOOLEAN DEFAULT TRUE,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

--
-- Table structure for table "settings"
--
CREATE TABLE "setting" (
    "id" SERIAL PRIMARY KEY,
    "key" VARCHAR(100) NOT NULL UNIQUE,
    "value" TEXT,
    "description" VARCHAR(255),
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

--
-- Table structure for table "articles" (Business Table 1)
--
CREATE TABLE "article" (
    "id" SERIAL PRIMARY KEY,
    "title" VARCHAR(255) NOT NULL,
    "content" TEXT,
    "author_id" INTEGER REFERENCES "user"("id"),
    "status" VARCHAR(20) DEFAULT 'draft', -- draft, published, archived
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

--
-- Table structure for table "comments" (Business Table 2)
--
CREATE TABLE "comment" (
    "id" SERIAL PRIMARY KEY,
    "article_id" INTEGER REFERENCES "article"("id") ON DELETE CASCADE,
    "user_id" INTEGER REFERENCES "user"("id"),
    "content" TEXT NOT NULL,
    "created_at" TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

--
-- Data for table "roles"
--
INSERT INTO "role" ("name", "description") VALUES
('admin', 'Administrator with full access'),
('editor', 'Can edit and publish content'),
('user', 'Regular user');

--
-- Data for table "users"
--
-- Note: Passwords here are plain text for demonstration. In production, use bcrypt/argon2.
INSERT INTO "user" ("username", "password", "email", "role_id", "is_active") VALUES
('admin_user', 'securepass123', 'admin@example.com', 1, TRUE),
('editor_dave', 'editpass456', 'dave@example.com', 2, TRUE),
('regular_jane', 'userpass789', 'jane@example.com', 3, TRUE);

--
-- Data for table "settings"
--
INSERT INTO "setting" ("key", "value", "description") VALUES
('site_name', 'My Awesome Framework', 'The name of the website'),
('maintenance_mode', 'false', 'Whether the site is in maintenance mode'),
('items_per_page', '20', 'Default pagination limit');

--
-- Data for table "articles"
--
INSERT INTO "article" ("title", "content", "author_id", "status") VALUES
('Welcome to the Framework', 'This is the first post showing off the new framework capabilities.', 1, 'published'),
('Getting Started', 'Here is how you get started with development...', 2, 'published'),
('Future Plans', 'We plan to add more features soon.', 1, 'draft');

--
-- Data for table "comments"
--
INSERT INTO "comment" ("article_id", "user_id", "content") VALUES
(1, 3, 'Great work! Can''t wait to see more.'),
(1, 2, 'Thanks!'),
(2, 3, 'This tutorial is very helpful.');
