CREATE TABLE tasks (
    id          BIGSERIAL PRIMARY KEY,
    title       TEXT    NOT NULL CHECK (title <> ''),
    description TEXT    NOT NULL DEFAULT '',
    completed   BOOLEAN NOT NULL DEFAULT FALSE
);
