CREATE TABLE IF NOT EXISTS tasks (
    name        TEXT PRIMARY KEY,
    lane        TEXT NOT NULL,
    board       TEXT NOT NULL DEFAULT '',
    description TEXT,
    status      TEXT,
    tags        TEXT,
    created_at  TEXT,
    created_by  TEXT,
    assigned_to TEXT,
    priority    TEXT,
    parent      TEXT,
    depends_on  TEXT,
    related     TEXT,
    due_date    TEXT,
    updated_at  TEXT,
    estimate    TEXT,
    executor    TEXT,
    file_path   TEXT NOT NULL,
    FOREIGN KEY (parent) REFERENCES tasks(name)
);

CREATE INDEX IF NOT EXISTS idx_tasks_lane ON tasks(lane);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_parent ON tasks(parent);
CREATE INDEX IF NOT EXISTS idx_tasks_assigned ON tasks(assigned_to);
CREATE INDEX IF NOT EXISTS idx_tasks_board ON tasks(board);

CREATE TABLE IF NOT EXISTS users (
    name        TEXT PRIMARY KEY,
    kind        TEXT NOT NULL,
    description TEXT,
    created_at  TEXT,
    created_by  TEXT,
    dir_path    TEXT NOT NULL
);
