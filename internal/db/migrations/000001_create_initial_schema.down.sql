-- Drop triggers
DROP TRIGGER IF EXISTS update_posts_updated_at ON posts;
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_poll_votes_user_id;
DROP INDEX IF EXISTS idx_poll_votes_poll_id;
DROP INDEX IF EXISTS idx_votes_user_id;
DROP INDEX IF EXISTS idx_votes_post_id;
DROP INDEX IF EXISTS idx_post_tags_post_id;
DROP INDEX IF EXISTS idx_post_tags_tag_id;
DROP INDEX IF EXISTS idx_posts_user_id;

-- Drop tables in reverse order of creation (to respect foreign key constraints)
DROP TABLE IF EXISTS poll_votes;
DROP TABLE IF EXISTS votes;
DROP TABLE IF EXISTS post_tags;
DROP TABLE IF EXISTS poll_options;
DROP TABLE IF EXISTS post_polls;
DROP TABLE IF EXISTS post_images;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS tags;

-- Drop extensions
DROP EXTENSION IF EXISTS "uuid-ossp";
