-- 0001_initial_schema.sql
-- Esquema inicial de Budgeteate v1.
-- Todos los montos monetarios se almacenan en centavos (INTEGER / int64).

CREATE TABLE areas (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK (length(trim(name)) > 0),
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE TABLE items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    area_id INTEGER NOT NULL REFERENCES areas(id) ON DELETE RESTRICT,
    name TEXT NOT NULL COLLATE NOCASE CHECK (length(trim(name)) > 0),
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (area_id, name)
);

CREATE TABLE monthly_periods (
    month TEXT PRIMARY KEY CHECK (
        month GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'
        AND CAST(substr(month, 1, 4) AS INTEGER) BETWEEN 2000 AND 2100
        AND CAST(substr(month, 6, 2) AS INTEGER) BETWEEN 1 AND 12
    ),
    base_salary_cents INTEGER NOT NULL DEFAULT 0 CHECK (base_salary_cents >= 0),
    notes TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE TABLE variable_incomes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    month TEXT NOT NULL REFERENCES monthly_periods(month) ON DELETE RESTRICT,
    description TEXT NOT NULL CHECK (length(trim(description)) > 0),
    amount_base_cents INTEGER NOT NULL CHECK (amount_base_cents > 0),
    original_currency TEXT CHECK (original_currency IS NULL OR length(original_currency) = 3),
    original_amount_cents INTEGER CHECK (original_amount_cents IS NULL OR original_amount_cents > 0),
    exchange_rate REAL CHECK (exchange_rate IS NULL OR exchange_rate > 0),
    income_date TEXT NOT NULL CHECK (
        income_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'
    ),
    source TEXT NOT NULL DEFAULT 'web' CHECK (source IN ('web', 'telegram')),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    CHECK (
        (original_currency IS NULL AND original_amount_cents IS NULL AND exchange_rate IS NULL)
        OR
        (original_currency IS NOT NULL AND original_amount_cents IS NOT NULL AND exchange_rate IS NOT NULL)
    )
);

CREATE TABLE budget_entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    month TEXT NOT NULL REFERENCES monthly_periods(month) ON DELETE RESTRICT,
    item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE RESTRICT,
    budgeted_cents INTEGER NOT NULL CHECK (budgeted_cents >= 0),
    is_paid INTEGER NOT NULL DEFAULT 0 CHECK (is_paid IN (0, 1)),
    paid_at TEXT,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (month, item_id)
);

CREATE TABLE expenses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    month TEXT NOT NULL REFERENCES monthly_periods(month) ON DELETE RESTRICT,
    item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE RESTRICT,
    description TEXT NOT NULL CHECK (length(trim(description)) > 0),
    amount_base_cents INTEGER NOT NULL CHECK (amount_base_cents > 0),
    original_currency TEXT CHECK (original_currency IS NULL OR length(original_currency) = 3),
    original_amount_cents INTEGER CHECK (original_amount_cents IS NULL OR original_amount_cents > 0),
    exchange_rate REAL CHECK (exchange_rate IS NULL OR exchange_rate > 0),
    expense_date TEXT NOT NULL CHECK (
        expense_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'
    ),
    source TEXT NOT NULL DEFAULT 'web' CHECK (source IN ('web', 'telegram')),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    CHECK (
        (original_currency IS NULL AND original_amount_cents IS NULL AND exchange_rate IS NULL)
        OR
        (original_currency IS NOT NULL AND original_amount_cents IS NOT NULL AND exchange_rate IS NOT NULL)
    )
);

CREATE TABLE bot_state (
    key TEXT PRIMARY KEY CHECK (length(trim(key)) > 0),
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE TABLE pending_actions (
    id TEXT PRIMARY KEY CHECK (length(trim(id)) > 0),
    chat_id INTEGER NOT NULL,
    action_type TEXT NOT NULL CHECK (length(trim(action_type)) > 0),
    payload_json TEXT NOT NULL,
    summary TEXT NOT NULL CHECK (length(trim(summary)) > 0),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'cancelled', 'expired')),
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Índices para consultas frecuentes de dashboard, filtros y bot
CREATE INDEX idx_items_area ON items (area_id, sort_order);
CREATE INDEX idx_variable_incomes_month ON variable_incomes (month, income_date);
CREATE INDEX idx_budget_entries_month ON budget_entries (month);
CREATE INDEX idx_expenses_month_item ON expenses (month, item_id);
CREATE INDEX idx_expenses_month_date ON expenses (month, expense_date DESC);
CREATE INDEX idx_pending_actions_chat_status ON pending_actions (chat_id, status);
