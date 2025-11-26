alter table users
    drop column if exists password_change_due_at,
    drop column if exists password_change_available_at,
    drop column if exists password_last_changed_at;
