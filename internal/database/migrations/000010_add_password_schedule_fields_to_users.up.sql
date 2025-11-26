alter table users
    add column if not exists password_change_due_at       timestamptz,
    add column if not exists password_change_available_at timestamptz,
    add column if not exists password_last_changed_at     timestamptz;
