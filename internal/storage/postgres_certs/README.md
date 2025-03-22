Для работы зашифрованного соединения нужны ключи и сертификаты, так можно сгенерировать самоподписанные:
```shell
openssl genrsa -out ca.key 4096
openssl req -x509 -new -nodes -key ca.key -sha256 -days 3650 -out ca.crt -subj "/CN=localhost_ca"

openssl genrsa -out server.key 2048
openssl req -new -key server.key -out server.csr -subj "/CN=localhost"
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days 365 -sha256

openssl genrsa -out client.key 2048
openssl req -new -key client.key -out client.csr -subj "/CN=localhost"
openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt -days 365 -sha256

```

CN у ca должен отличаться!
При сборке докер образа нужно добавить сертификат CA в доверенные:
```dockerfile
FROM postgres:latest

USER root

RUN apt-get update && apt-get install -y ca-certificates && update-ca-certificates

COPY ./internal/storage/postgres_certs /etc/postgresql/certs/
COPY ./scripts/init_test_db.sh /docker-entrypoint-initdb.d/init_test_db.sh

RUN chmod -R 755 /etc/postgresql/certs/ \
    && chmod 600 /etc/postgresql/certs/server.crt /etc/postgresql/certs/server.key \
    && chown -R postgres:postgres /etc/postgresql/certs/

COPY ./internal/storage/postgres_certs/ca.crt /usr/local/share/ca-certificates/ca.crt
RUN update-ca-certificates

RUN chmod +x /docker-entrypoint-initdb.d/init_test_db.sh

USER postgres

ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["postgres"]
```
