-- Email invoices with reminders, public invoice links, DuitNow QR.
ALTER TABLE settings
    ADD COLUMN reminders_enabled boolean NOT NULL DEFAULT false,
    ADD COLUMN duitnow_qr        bytea;

-- 244 random bits; gen_random_uuid uses the server's strong random source
ALTER TABLE invoices
    ADD COLUMN public_token text NOT NULL UNIQUE
        DEFAULT replace(gen_random_uuid()::text, '-', '') || replace(gen_random_uuid()::text, '-', '');

CREATE TABLE invoice_emails (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    invoice_id bigint NOT NULL REFERENCES invoices ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('invoice', 'reminder')),
    stage      text, -- reminder stage such as 'after-7'; NULL for manual sends
    to_email   text NOT NULL,
    sent_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (invoice_id, stage) -- each reminder goes out once
);
CREATE INDEX invoice_emails_user_sent ON invoice_emails (user_id, sent_at);
