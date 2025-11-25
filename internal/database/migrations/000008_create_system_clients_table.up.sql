create table if not exists system_clients
(
    id                 serial primary key,
    name               text        not null,
    client_id          text        not null unique,
    client_secret_hash text        not null,
    scopes             text[]      not null default array []::text[],
    is_active          boolean     not null default true,
    last_used_at       timestamptz,
    created_at         timestamptz not null default now(),
    updated_at         timestamptz not null default now(),
    deleted_at         timestamptz
);
