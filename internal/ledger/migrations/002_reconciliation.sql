-- Each run compares the ledger with contract state at one block.
CREATE TABLE reconciliation_runs (
    id           bigserial   PRIMARY KEY,
    block_number bigint      NOT NULL,
    trigger      text        NOT NULL, -- schedule, console, cli
    started_at   timestamptz NOT NULL,
    finished_at  timestamptz NOT NULL,
    checks       integer     NOT NULL,
    mismatches   integer     NOT NULL,
    error        text
);
CREATE INDEX reconciliation_runs_recent ON reconciliation_runs (id DESC);

CREATE TABLE reconciliation_items (
    run_id       bigint NOT NULL REFERENCES reconciliation_runs (id) ON DELETE CASCADE,
    scope        text   NOT NULL, -- supply, institution, wallet, pledge, restriction, investor, agent
    subject      text   NOT NULL, -- wallet address, institution code, ...
    field        text   NOT NULL,
    ledger_value text   NOT NULL,
    chain_value  text   NOT NULL
);
CREATE INDEX reconciliation_items_run ON reconciliation_items (run_id);

-- Operator actions on the ledger, such as a rebuild after a mismatch.
CREATE TABLE ledger_actions (
    id         bigserial   PRIMARY KEY,
    action     text        NOT NULL,
    reason     text        NOT NULL,
    run_id     bigint      REFERENCES reconciliation_runs (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
