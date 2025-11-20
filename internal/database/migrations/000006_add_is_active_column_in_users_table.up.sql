alter table users add column if not exists is_active boolean not null default false;

update users set is_active = true;
