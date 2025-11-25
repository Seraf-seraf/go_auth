insert into system_clients (name,
                            client_id,
                            client_secret_hash,
                            scopes,
                            is_active)
select 'face_id_app',
       'face_id_app',
       '$2b$12$GOef3Fd1DvE9zsaayP5NyuBOc3MrDlr3vcNuQsGUlb/.XSvO.SONa',
       array ['tokens.issue']::text[],
       true
where not exists (select 1
                  from system_clients
                  where client_id = 'face_id_app');
