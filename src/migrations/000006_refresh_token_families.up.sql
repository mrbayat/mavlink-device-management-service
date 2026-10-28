-- One family is the rotation chain of a single login. Every refresh token
-- issued from that login carries the same family_id, so a presented token is
-- judged against the chain rather than on its own.
--
-- session_id is the client identity of that login. There is no sessions table.
-- A family is revoked, never hard-deleted: a deleted row could look alive again
-- if the policy is later relaxed.
--
-- abuse_count is consecutive stale presentations one generation behind the
-- head. A successful rotation clears it. That clearing is not in this phase.
CREATE TABLE IF NOT EXISTS refresh_token_families (
    family_id      UUID PRIMARY KEY,
    user_id        UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    session_id     UUID NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    revoked_at     TIMESTAMPTZ NULL,
    revoked_reason TEXT NULL,
    abuse_count    INTEGER NOT NULL DEFAULT 0,
    CONSTRAINT refresh_token_families_abuse_count_ck CHECK (abuse_count >= 0),
    CONSTRAINT refresh_token_families_revoked_reason_ck CHECK (
        revoked_reason IS NULL OR revoked_reason IN (
            'head_gap',
            'abuse_threshold',
            'logout_all',
            'logout_session',
            'session_mismatch',
            'role_mismatch',
            'account_disabled'
        )
    )
);

CREATE INDEX IF NOT EXISTS refresh_token_families_user_idx
    ON refresh_token_families (user_id);

CREATE INDEX IF NOT EXISTS refresh_token_families_user_session_idx
    ON refresh_token_families (user_id, session_id);
