insert into users (email,
                   password,
                   created_at,
                   updated_at,
                   deleted_at,
                   can_force_update_password)
values ('admin_sso@test.com',
        '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
        now(),
        now(),
        null,
        true);
