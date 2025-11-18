alter table passwords_history
    add column if not exists expires_at timestamptz not null default now() + interval '42 days';
