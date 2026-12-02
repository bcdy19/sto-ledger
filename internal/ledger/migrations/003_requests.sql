-- Requests from account institutions. Unlike the book, these rows are the off-chain source of truth:
-- a ledger rebuild never touches them.
CREATE TABLE requests (
    id              bigserial   PRIMARY KEY,
    idempotency_key text        NOT NULL UNIQUE,
    body_hash       text        NOT NULL,
    kind            text        NOT NULL,
    params          jsonb       NOT NULL,
    -- bytes32 instruction id (0x hex) and its readable form; null for registry requests.
    instruction_id  text        UNIQUE,
    instruction     text,
    status          text        NOT NULL DEFAULT 'requested'
                    CHECK (status IN ('requested', 'signed', 'sent', 'executed', 'failed', 'rejected')),
    signer          text,
    nonce           bigint,
    tx_hash         text,
    raw_tx          bytea,
    block_number    bigint,
    gas_used        bigint,
    error           text,
    callback_url    text,
    send_attempts   integer     NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now(),
    signed_at       timestamptz,
    sent_at         timestamptz,
    finished_at     timestamptz
);
CREATE INDEX requests_open ON requests (status, id) WHERE status IN ('requested', 'signed', 'sent');
CREATE INDEX requests_recent ON requests (id DESC);

-- Every status change, for the timeline in the console.
CREATE TABLE request_events (
    request_id bigint      NOT NULL REFERENCES requests (id),
    status     text        NOT NULL,
    note       text,
    at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX request_events_request ON request_events (request_id, at);

-- Next nonce per signing account, allocated inside the transaction that marks a request signed.
CREATE TABLE signer_nonces (
    signer     text   PRIMARY KEY,
    next_nonce bigint NOT NULL
);

-- Outbox for result callbacks: written in the same transaction as the final status.
CREATE TABLE callback_deliveries (
    id              bigserial   PRIMARY KEY,
    request_id      bigint      NOT NULL REFERENCES requests (id),
    url             text        NOT NULL,
    payload         jsonb       NOT NULL,
    status          text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'delivered', 'failed')),
    attempts        integer     NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error      text,
    delivered_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX callback_deliveries_due ON callback_deliveries (next_attempt_at) WHERE status = 'pending';
