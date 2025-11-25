create table passwords_history
(
    id            serial primary key,
    user_id       bigint                                 not null references users (id) on delete cascade,
    password_hash text                                   not null,
    created_at timestamptz default now() not null
);
