#!/bin/bash
set -e

# Создаем директории для сертификатов
mkdir -p internal/storage/{server,jwt,postgres,redis}_secrets

# Генерация JWT ключей
echo "Generating JWT keys..."
openssl genpkey -algorithm RSA -out internal/storage/jwt_secrets/private_key.pem
openssl rsa -pubout -in internal/storage/jwt_secrets/private_key.pem -out internal/storage/jwt_secrets/public_key.pem

# Генерация единого CA сертификата
echo "Generating CA certificate..."
openssl req -x509 -newkey rsa:4096 -keyout internal/storage/server_secrets/ca.key -out internal/storage/server_secrets/ca.crt -days 365 -nodes -subj "/CN=ritm-sso-ca" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"

# Генерация серверного сертификата
echo "Generating server certificate..."
openssl genrsa -out internal/storage/server_secrets/server.key 4096
openssl req -new -key internal/storage/server_secrets/server.key -out internal/storage/server_secrets/server.csr -subj "/CN=ritm-sso-server" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in internal/storage/server_secrets/server.csr -CA internal/storage/server_secrets/ca.crt -CAkey internal/storage/server_secrets/ca.key -CAcreateserial -out internal/storage/server_secrets/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Копируем CA сертификат для PostgreSQL и Redis
cp internal/storage/server_secrets/ca.crt internal/storage/postgres_secrets/ca.crt
cp internal/storage/server_secrets/ca.crt internal/storage/redis_secrets/ca.crt

# Генерация сертификатов PostgreSQL
echo "Generating PostgreSQL certificates..."
openssl genrsa -out internal/storage/postgres_secrets/server.key 4096
openssl req -new -key internal/storage/postgres_secrets/server.key -out internal/storage/postgres_secrets/server.csr -subj "/CN=ritm-sso-postgres" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in internal/storage/postgres_secrets/server.csr -CA internal/storage/server_secrets/ca.crt -CAkey internal/storage/server_secrets/ca.key -CAcreateserial -out internal/storage/postgres_secrets/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация клиентского сертификата PostgreSQL
echo "Generating PostgreSQL client certificate..."
openssl genrsa -out internal/storage/postgres_secrets/client.key 4096
openssl req -new -key internal/storage/postgres_secrets/client.key -out internal/storage/postgres_secrets/client.csr -subj "/CN=ritm-sso-postgres-client" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in internal/storage/postgres_secrets/client.csr -CA internal/storage/server_secrets/ca.crt -CAkey internal/storage/server_secrets/ca.key -CAcreateserial -out internal/storage/postgres_secrets/client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация сертификатов Redis
echo "Generating Redis certificates..."
openssl genrsa -out internal/storage/redis_secrets/server.key 4096
openssl req -new -key internal/storage/redis_secrets/server.key -out internal/storage/redis_secrets/server.csr -subj "/CN=ritm-sso-redis" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in internal/storage/redis_secrets/server.csr -CA internal/storage/server_secrets/ca.crt -CAkey internal/storage/server_secrets/ca.key -CAcreateserial -out internal/storage/redis_secrets/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация клиентского сертификата Redis
echo "Generating Redis client certificate..."
openssl genrsa -out internal/storage/redis_secrets/client.key 4096
openssl req -new -key internal/storage/redis_secrets/client.key -out internal/storage/redis_secrets/client.csr -subj "/CN=ritm-sso-redis-client" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in internal/storage/redis_secrets/client.csr -CA internal/storage/server_secrets/ca.crt -CAkey internal/storage/server_secrets/ca.key -CAcreateserial -out internal/storage/redis_secrets/client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Установка правильных прав доступа
echo "Setting correct permissions..."
find internal/storage -type f -name "*.key" -exec chmod 600 {} \;
find internal/storage -type f -name "*.crt" -exec chmod 644 {} \;
find internal/storage -type f -name "*.pem" -exec chmod 600 {} \;
find internal/storage -type f -name "*.csr" -exec chmod 644 {} \;

echo "Certificate generation completed successfully!"
