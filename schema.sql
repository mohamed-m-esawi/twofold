-- Blocks the command that fired the trigger.
CREATE OR REPLACE FUNCTION forbid_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION '% is not allowed on %', TG_OP, TG_TABLE_NAME;
END;
$$;

-- accounts ------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS accounts (
  id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
  name       VARCHAR(255) NOT NULL,
  currency   VARCHAR(3)   NOT NULL,
  status     VARCHAR(20)  NOT NULL DEFAULT 'active',
  balance    BIGINT       NOT NULL DEFAULT 0, -- in minor units, such as cents
  created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,

  -- Needed by the (account_id, currency) foreign key in entries.
  CONSTRAINT accounts_id_currency_key UNIQUE (id, currency),
  CONSTRAINT accounts_status_check CHECK (status IN ('active', 'frozen', 'closed')),
  CONSTRAINT accounts_closed_is_empty_check CHECK (NOT (status = 'closed' AND balance <> 0))
);

-- Accounts are closed with status = 'closed', never deleted.
-- UPDATE stays allowed because balance and status change.
CREATE OR REPLACE TRIGGER accounts_no_hard_delete
BEFORE DELETE OR TRUNCATE ON accounts
FOR EACH STATEMENT EXECUTE FUNCTION forbid_change();

-- transactions --------------------------------------------------------------

CREATE TABLE IF NOT EXISTS transactions (
  id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  idempotency_key UUID        NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

  CONSTRAINT transactions_idempotency_key_key UNIQUE (idempotency_key)
);

-- Append-only: to fix a mistake, add a reversing transaction.
CREATE OR REPLACE TRIGGER transactions_append_only
BEFORE UPDATE OR DELETE OR TRUNCATE ON transactions
FOR EACH STATEMENT EXECUTE FUNCTION forbid_change();

-- entries -------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS entries (
  id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  transaction_id UUID        NOT NULL,
  account_id     UUID        NOT NULL,
  amount         BIGINT      NOT NULL, -- in minor units, such as cents
  currency       VARCHAR(3)  NOT NULL,
  operation      VARCHAR(10) NOT NULL, -- credit = money in, debit = money out
  created_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

  CONSTRAINT entries_transaction_id_fkey
    FOREIGN KEY (transaction_id) REFERENCES transactions (id),
  -- Uses both columns so an entry must match its account's currency.
  CONSTRAINT entries_account_id_currency_fkey
    FOREIGN KEY (account_id, currency) REFERENCES accounts (id, currency)
    ON UPDATE RESTRICT
    ON DELETE RESTRICT,
  CONSTRAINT entries_amount_check CHECK (amount > 0),
  CONSTRAINT entries_operation_check CHECK (operation IN ('credit', 'debit'))
);

-- Append-only: to fix a mistake, add a reversing transaction.
CREATE OR REPLACE TRIGGER entries_append_only
BEFORE UPDATE OR DELETE OR TRUNCATE ON entries
FOR EACH STATEMENT EXECUTE FUNCTION forbid_change();
