-- Clears from a copy of the live database everything that could sign someone in, before the copy
-- leaves the host (task db:pull). It runs on the copy, in one transaction, with foreign keys off,
-- so a row deleted here takes nothing else with it.

-- Who is signed in, which device may sign in, and the codes that let another in. A copy is signed
-- in to with homelibrary dev-session.
DELETE FROM sessions;
DELETE FROM passkeys;
DELETE FROM setup_codes;

-- The addresses given out. Each link stays with what it shows; no token's hash is ever this.
UPDATE shares SET token_hash = 'blanked-' || id;
UPDATE calendar_links SET token_hash = 'blanked-' || id;
