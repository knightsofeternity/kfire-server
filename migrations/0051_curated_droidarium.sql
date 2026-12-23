-- 0051: make DROIDARIUM detectable, the game a guild member (Nénos) is making:
-- droids assembled piece by piece, elements, an open world. It is in no store
-- and not in Discord's detectable list, so there is no row to match. Curated
-- row with discord_app_id NULL, which UpsertGames (keyed on discord_app_id)
-- never touches or deletes: it survives an admin "sync games" re-seed.
-- Mirrors 0028 (WoW Ascension). The icon ships with the web app.
BEGIN;

INSERT INTO games (name, slug, executable_names, platform, icon_url, discord_app_id, steam_app_id)
SELECT 'Droidarium',
       'droidarium',
       ARRAY['droidarium.exe'],
       'pc',
       'https://kfire.guilde-ke.fr/game-icons/droidarium.png',
       NULL,
       NULL
WHERE NOT EXISTS (SELECT 1 FROM games WHERE slug = 'droidarium');

COMMIT;
