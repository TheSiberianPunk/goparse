-- инит бд при первом запуске контейнера
CREATE TABLE IF NOT EXISTS tasks (
    task_id VARCHAR(64) PRIMARY KEY,
    url     TEXT NOT NULL,
    status  VARCHAR(32) NOT NULL,
    book_id VARCHAR(64) NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS books (
    book_id   VARCHAR(64) PRIMARY KEY,
    task_id   VARCHAR(64) NOT NULL,
    url       TEXT NOT NULL,
    title     TEXT NOT NULL,
    epub_path TEXT NOT NULL
);