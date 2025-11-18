alter table users
    add column if not exists can_force_update_password boolean not null default false;
