CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Core Tables
CREATE TABLE users (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email            TEXT UNIQUE NOT NULL,
    hashed_password  TEXT NOT NULL,
    base_currency    VARCHAR(3) DEFAULT 'THB',
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE books (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    icon        TEXT,
    color       VARCHAR(7),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE accounts (
    id                    UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    book_id               UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    name                  TEXT NOT NULL,
    type                  VARCHAR(20) NOT NULL CHECK (type IN ('cash', 'bank', 'credit_card', 'liability')),
    balance               NUMERIC(15, 2) NOT NULL DEFAULT 0,
    currency              VARCHAR(3) DEFAULT 'THB',
    credit_limit          NUMERIC(15, 2),
    billing_date          INT,
    due_date              INT,
    include_billing_date  BOOLEAN DEFAULT FALSE,
    created_at            TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE categories (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    book_id     UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    parent_id   UUID REFERENCES categories(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    type        VARCHAR(10) CHECK (type IN ('income', 'expense')),
    icon        TEXT,
    color       VARCHAR(7),
    is_default  BOOLEAN DEFAULT FALSE,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE transactions (
    id                     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    book_id                UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    from_account_id        UUID REFERENCES accounts(id),
    to_account_id          UUID REFERENCES accounts(id),
    category_id            UUID REFERENCES categories(id),
    amount                 NUMERIC(15, 2) NOT NULL,
    type                   VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense', 'transfer', 'claim', 'refund')),
    note                   TEXT,
    tags                   TEXT[],
    transaction_date       DATE NOT NULL DEFAULT CURRENT_DATE,
    parent_transaction_id  UUID REFERENCES transactions(id),
    created_at             TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE budgets (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    book_id     UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    amount      NUMERIC(15, 2) NOT NULL,
    period      VARCHAR(10) NOT NULL DEFAULT 'monthly' CHECK (period IN ('monthly', 'yearly')),
    start_date  DATE NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Junction table for Many-to-Many: Budgets <-> Categories
CREATE TABLE budget_categories (
    budget_id    UUID NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    category_id  UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    PRIMARY KEY (budget_id, category_id)
);

CREATE TABLE installment_plans (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    book_id         UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    account_id      UUID NOT NULL REFERENCES accounts(id),
    category_id     UUID NOT NULL REFERENCES categories(id),
    name            TEXT NOT NULL,
    total_amount    NUMERIC(15, 2) NOT NULL,
    total_periods   INT NOT NULL,
    current_period  INT NOT NULL DEFAULT 0,
    interest_rate   NUMERIC(5, 4) NOT NULL DEFAULT 0,
    start_date      DATE NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'cancelled')),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE saving_goals (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    book_id         UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    target_amount   NUMERIC(15, 2) NOT NULL,
    current_amount  NUMERIC(15, 2) NOT NULL DEFAULT 0,
    deadline        DATE,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_books_user_id           ON books(user_id);
CREATE INDEX idx_accounts_book_id        ON accounts(book_id);
CREATE INDEX idx_categories_book_id      ON categories(book_id);
CREATE INDEX idx_categories_parent_id    ON categories(parent_id);
CREATE INDEX idx_transactions_book_id    ON transactions(book_id);
CREATE INDEX idx_transactions_date       ON transactions(transaction_date);
CREATE INDEX idx_transactions_parent_id  ON transactions(parent_transaction_id);
CREATE INDEX idx_budgets_book_id         ON budgets(book_id);
CREATE INDEX idx_installments_book_id    ON installment_plans(book_id);
CREATE INDEX idx_saving_goals_book_id    ON saving_goals(book_id);
