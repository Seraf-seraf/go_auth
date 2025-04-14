create table users (
    id bigserial primary key,
    email varchar(255) unique not null,
    password text not null,
    created_at timestamp null,
    updated_at timestamp null,
    deleted_at timestamp null
)
