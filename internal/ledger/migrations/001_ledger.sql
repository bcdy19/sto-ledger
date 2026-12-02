-- Off-chain account book rebuilt from the token and registry events.
-- Amounts are numeric(78,0) so any uint256 fits; addresses are stored checksummed.

CREATE TABLE indexer_cursor (
    chain_id     bigint      NOT NULL,
    token        text        NOT NULL,
    block_number bigint      NOT NULL,
    block_hash   text        NOT NULL,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, token)
);

-- Every decoded event, kept as the audit trail behind each balance.
CREATE TABLE chain_events (
    id             bigserial PRIMARY KEY,
    block_number   bigint      NOT NULL,
    block_hash     text        NOT NULL,
    block_time     timestamptz NOT NULL,
    tx_hash        text        NOT NULL,
    log_index      integer     NOT NULL,
    event          text        NOT NULL,
    instruction_id text,
    wallet         text,
    counterparty   text,
    amount         numeric(78, 0),
    detail         jsonb       NOT NULL DEFAULT '{}',
    UNIQUE (tx_hash, log_index)
);
CREATE INDEX chain_events_wallet ON chain_events (wallet, block_number DESC);
CREATE INDEX chain_events_counterparty ON chain_events (counterparty, block_number DESC);
CREATE INDEX chain_events_instruction ON chain_events (instruction_id);

CREATE TABLE investors (
    wallet           text    PRIMARY KEY,
    investor_id      text    NOT NULL,
    institution      text    NOT NULL,
    verified         boolean NOT NULL,
    registered_block bigint  NOT NULL,
    updated_block    bigint  NOT NULL
);

CREATE TABLE agents (
    agent         text   PRIMARY KEY,
    institution   text   NOT NULL,
    updated_block bigint NOT NULL
);

-- balance moves with Transfer events; seized, pledges and restrictions take the "after" value each event carries.
CREATE TABLE holdings (
    wallet        text           PRIMARY KEY,
    balance       numeric(78, 0) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    seized        numeric(78, 0) NOT NULL DEFAULT 0 CHECK (seized >= 0),
    updated_block bigint         NOT NULL
);

CREATE TABLE pledges (
    wallet  text           NOT NULL,
    pledgee text           NOT NULL,
    amount  numeric(78, 0) NOT NULL CHECK (amount > 0),
    PRIMARY KEY (wallet, pledgee)
);

CREATE TABLE restrictions (
    wallet text           NOT NULL,
    reason integer        NOT NULL,
    amount numeric(78, 0) NOT NULL CHECK (amount > 0),
    PRIMARY KEY (wallet, reason)
);

-- Instruction ids seen on chain. One instruction can emit several events (release then redeem).
CREATE TABLE instructions (
    instruction_id text   PRIMARY KEY,
    first_event    text   NOT NULL,
    tx_hash        text   NOT NULL,
    block_number   bigint NOT NULL
);

CREATE VIEW holding_breakdown AS
SELECT h.wallet,
       i.institution,
       coalesce(i.verified, false)                                 AS verified,
       h.balance,
       coalesce(p.total, 0)                                        AS pledged,
       h.seized,
       coalesce(r.total, 0)                                        AS restricted,
       h.balance - coalesce(p.total, 0) - h.seized - coalesce(r.total, 0) AS available,
       h.updated_block
FROM holdings h
LEFT JOIN investors i ON i.wallet = h.wallet
LEFT JOIN (SELECT wallet, sum(amount) AS total FROM pledges GROUP BY wallet) p ON p.wallet = h.wallet
LEFT JOIN (SELECT wallet, sum(amount) AS total FROM restrictions GROUP BY wallet) r ON r.wallet = h.wallet;
