create table refresh_tokens (
    id serial primary key,
    token varchar(255) unique not null,
    user_id bigint references users(id) not null,
    created_at timestamp null,
    expires_at timestamp not null,
    last_used_at timestamp null
)
