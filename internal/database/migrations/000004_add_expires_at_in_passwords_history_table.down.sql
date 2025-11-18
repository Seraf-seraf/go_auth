alter table passwords_history
    drop column if exists expires_at;
