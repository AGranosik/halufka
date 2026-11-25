-- +goose Up
-- Case- and accent-insensitive comparison for login, name and surname (REQ-010, REQ-011).
-- ICU level 1 compares base letters only: 'Jose', 'JOSE' and 'José' are equal.
-- Punctuation stays significant: 'ab.cde' and 'abcde' are different.
-- Nondeterministic collations do not support regular expressions, so the CHECK
-- constraints in 0003 cast to COLLATE "C" before they match.
CREATE COLLATION halufka_ci_ai (
    provider = icu,
    locale = 'und-u-ks-level1',
    deterministic = false
);
