-- +goose Up
-- User accounts (REQ-002, REQ-003, REQ-007 to REQ-011, REQ-016, REQ-020, REQ-035, REQ-037, REQ-040, REQ-042).
-- login, name and surname use halufka_ci_ai, so their UNIQUE constraints ignore case and accents.
-- Soft delete only: status 'deleted' with deleted_at set. A deleted row keeps its login and name pair reserved.
-- The admin account is a row with is_admin = true (at most one: 0004). It can never be deleted.
-- The password hash must be an Argon2id encoded string with the parameters of REQ-016.
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY,
    login         text COLLATE halufka_ci_ai NOT NULL,
    password_hash text NOT NULL,
    name          text COLLATE halufka_ci_ai NOT NULL,
    surname       text COLLATE halufka_ci_ai NOT NULL,
    is_admin      boolean NOT NULL DEFAULT false,
    status        text NOT NULL DEFAULT 'active',
    created_at    timestamptz NOT NULL DEFAULT now(),
    deleted_at    timestamptz,
    CONSTRAINT users_pkey PRIMARY KEY (id),
    CONSTRAINT users_login_key UNIQUE (login),
    CONSTRAINT users_name_surname_key UNIQUE (name, surname),
    CONSTRAINT users_login_check CHECK ((login COLLATE "C") ~ '^[A-Za-z0-9._-]{5,30}$'),
    CONSTRAINT users_name_check CHECK (char_length(name) BETWEEN 2 AND 50
        AND (name COLLATE "C") = btrim(name COLLATE "C", ' ')
        AND (name COLLATE "C") = translate(name COLLATE "C", '0123456789!"#$%&()*+,./:;<=>?@^_`{|}~[]' || chr(92), '')
        AND NOT ((name COLLATE "C") ~ '[[:cntrl:]]')),
    CONSTRAINT users_surname_check CHECK (char_length(surname) BETWEEN 2 AND 50
        AND (surname COLLATE "C") = btrim(surname COLLATE "C", ' ')
        AND (surname COLLATE "C") = translate(surname COLLATE "C", '0123456789!"#$%&()*+,./:;<=>?@^_`{|}~[]' || chr(92), '')
        AND NOT ((surname COLLATE "C") ~ '[[:cntrl:]]')),
    CONSTRAINT users_password_hash_check CHECK (starts_with(password_hash, '$argon2id$v=19$m=19456,t=2,p=1$')),
    CONSTRAINT users_status_check CHECK (status IN ('active', 'deleted')),
    CONSTRAINT users_status_deleted_at_check CHECK ((status = 'deleted') = (deleted_at IS NOT NULL)),
    CONSTRAINT users_admin_not_deleted_check CHECK (NOT (is_admin AND status = 'deleted'))
);
