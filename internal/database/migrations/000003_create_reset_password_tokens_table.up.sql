create table reset_password_tokens (
   id serial primary key,
   token varchar(255) unique not null,
   user_id bigint references users(id) not null,
   expires_at timestamp not null,
   created_at timestamp null
)
