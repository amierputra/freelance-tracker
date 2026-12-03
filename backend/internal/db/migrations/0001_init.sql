CREATE TABLE users (
    id            bigserial PRIMARY KEY,
    email         text NOT NULL UNIQUE, -- stored lowercased
    password_hash text NOT NULL,
    name          text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY, -- sha256 of the cookie token
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE settings (
    user_id              bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    business_name        text NOT NULL DEFAULT '',
    business_email       text NOT NULL DEFAULT '',
    business_phone       text NOT NULL DEFAULT '',
    business_address     text NOT NULL DEFAULT '',
    bank_name            text NOT NULL DEFAULT '',
    bank_account_name    text NOT NULL DEFAULT '',
    bank_account_number  text NOT NULL DEFAULT '',
    invoice_prefix       text NOT NULL DEFAULT 'INV',
    next_invoice_number  integer NOT NULL DEFAULT 1 CHECK (next_invoice_number >= 1),
    invoice_notes        text NOT NULL DEFAULT '',
    payment_terms_days   integer NOT NULL DEFAULT 14 CHECK (payment_terms_days BETWEEN 0 AND 365),
    default_hourly_rate  numeric(12,2) NOT NULL DEFAULT 0 CHECK (default_hourly_rate >= 0),
    onboarding_dismissed boolean NOT NULL DEFAULT false,
    updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE clients (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    name       text NOT NULL,
    company    text NOT NULL DEFAULT '',
    email      text NOT NULL DEFAULT '',
    phone      text NOT NULL DEFAULT '',
    notes      text NOT NULL DEFAULT '',
    status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX clients_user_id_idx ON clients (user_id);

CREATE TABLE projects (
    id           bigserial PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    client_id    bigint NOT NULL REFERENCES clients ON DELETE CASCADE,
    title        text NOT NULL,
    description  text NOT NULL DEFAULT '',
    status       text NOT NULL DEFAULT 'lead'
                 CHECK (status IN ('lead', 'in_progress', 'review', 'completed', 'cancelled')),
    pricing_type text NOT NULL DEFAULT 'fixed' CHECK (pricing_type IN ('fixed', 'hourly')),
    amount       numeric(12,2) NOT NULL DEFAULT 0 CHECK (amount >= 0),
    start_date   date,
    deadline     date,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX projects_user_id_idx ON projects (user_id);
CREATE INDEX projects_client_id_idx ON projects (client_id);

CREATE TABLE payments (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    project_id bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    label      text NOT NULL DEFAULT 'Payment',
    amount     numeric(12,2) NOT NULL CHECK (amount > 0),
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'paid')),
    due_date   date,
    paid_date  date,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX payments_user_id_idx ON payments (user_id);
CREATE INDEX payments_project_id_idx ON payments (project_id);

CREATE TABLE time_entries (
    id          bigserial PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    project_id  bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    payment_id  bigint REFERENCES payments ON DELETE SET NULL,
    date        date NOT NULL,
    hours       numeric(5,2) NOT NULL CHECK (hours > 0 AND hours <= 24),
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX time_entries_user_id_idx ON time_entries (user_id);
CREATE INDEX time_entries_project_id_idx ON time_entries (project_id);
CREATE INDEX time_entries_payment_id_idx ON time_entries (payment_id);

CREATE TABLE invoices (
    id             bigserial PRIMARY KEY,
    user_id        bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    invoice_number text NOT NULL,
    client_id      bigint NOT NULL REFERENCES clients ON DELETE CASCADE,
    project_id     bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    payment_id     bigint REFERENCES payments ON DELETE SET NULL,
    issue_date     date NOT NULL,
    due_date       date,
    subtotal       numeric(12,2) NOT NULL,
    total          numeric(12,2) NOT NULL CHECK (total > 0),
    currency       text NOT NULL DEFAULT 'MYR',
    line_items     jsonb NOT NULL,
    notes          text NOT NULL DEFAULT '',
    status         text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'sent', 'paid')),
    bill_from      jsonb NOT NULL,
    bill_to        jsonb NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, invoice_number)
);
CREATE INDEX invoices_client_id_idx ON invoices (client_id);
CREATE INDEX invoices_project_id_idx ON invoices (project_id);
CREATE INDEX invoices_payment_id_idx ON invoices (payment_id);
