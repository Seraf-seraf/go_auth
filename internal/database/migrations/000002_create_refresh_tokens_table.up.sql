create table refresh_tokens (
    id serial primary key,
    token text unique not null,
    user_id bigint references users(id) on delete cascade on update cascade not null,
    created_at timestamp null,
    expires_at timestamp not null,
    last_used_at timestamp null
)
