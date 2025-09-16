DROP INDEX IF EXISTS idx_videos_playlist_id;
DROP INDEX IF EXISTS idx_users_email;

DROP TABLE IF EXISTS user_playlist_access;
DROP TABLE IF EXISTS videos;
DROP TABLE IF EXISTS playlists;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS payment_status;
DROP TYPE IF EXISTS user_role;
