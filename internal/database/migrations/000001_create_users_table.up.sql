create table users (
    id bigserial primary key,
    email varchar(255) unique not null,
    password text not null,
    created_at timestamptz null,
    updated_at timestamptz null,
    deleted_at timestamptz null
)
