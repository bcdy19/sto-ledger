-- The deployment this database belongs to. The book has no chain or token column, so mixing two
-- deployments in one database would silently merge their balances; the server refuses instead.
CREATE TABLE ledger_deployment (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    chain_id  bigint  NOT NULL,
    token     text    NOT NULL
);
