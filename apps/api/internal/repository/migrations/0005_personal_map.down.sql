ALTER TABLE profiles
    DROP COLUMN IF EXISTS favorite_artist,
    DROP COLUMN IF EXISTS favorite_song;
