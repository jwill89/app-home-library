-- +goose Up

-- Whether a document's image has had what it says beside its picture (where and when it was
-- taken, and on what) taken out. One uploaded from now on has it done as it is kept; those kept
-- before have it done once, by the server after it starts, which marks each here. It means
-- nothing of a PDF, which is kept as it comes.
ALTER TABLE document_files ADD COLUMN stripped INTEGER NOT NULL DEFAULT 0 CHECK (stripped IN (0, 1));

PRAGMA user_version = 42;

-- +goose Down
ALTER TABLE document_files DROP COLUMN stripped;
PRAGMA user_version = 41;
