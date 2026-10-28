-- Fails if any row still has a NULL fingerprint.
ALTER TABLE identities
    ALTER COLUMN fingerprint SET NOT NULL;
