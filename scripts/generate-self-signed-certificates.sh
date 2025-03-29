#!/bin/bash
set -e

# Создаем директории для сертификатов
mkdir -p certs/{http_server,api_gateway,jwt,postgres,redis,grpc_server}

# Генерация JWT ключей
echo "Generating JWT keys..."
openssl genpkey -algorithm RSA -out certs/jwt/private_key.pem
openssl rsa -pubout -in certs/jwt/private_key.pem -out certs/jwt/public_key.pem

# Генерация единого CA сертификата
echo "Generating CA certificate..."
openssl req -x509 -newkey rsa:4096 -keyout certs/http_server/ca.key -out certs/http_server/ca.crt -days 365 -nodes -subj "/CN=ritm-sso-ca" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"

# Генерация сертификатов для HTTP сервера
echo "Generating HTTP server certificates..."
openssl genrsa -out certs/http_server/server.key 4096
openssl req -new -key certs/http_server/server.key -out certs/http_server/server.csr -subj "/CN=ritm-sso-http-server" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1,DNS:ritm-sso-http-server"
openssl x509 -req -in certs/http_server/server.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/http_server/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1,DNS:ritm-sso-http-server")

# Генерация сертификатов для gRPC сервера
echo "Generating gRPC server certificates..."
openssl genrsa -out certs/grpc_server/server.key 4096
openssl req -new -key certs/grpc_server/server.key -out certs/grpc_server/server.csr -subj "/CN=ritm-sso-grpc-server" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1,DNS:ritm-sso-grpc-server"
openssl x509 -req -in certs/grpc_server/server.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/grpc_server/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1,DNS:ritm-sso-grpc-server")

# Генерация клиентских сертификатов для API Gateway
echo "Generating API Gateway client certificates..."
openssl genrsa -out certs/api_gateway/client.key 4096
openssl req -new -key certs/api_gateway/client.key -out certs/api_gateway/client.csr -subj "/CN=ritm-sso-api-gateway-client" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1,DNS:ritm-sso-api-gateway-client"
openssl x509 -req -in certs/api_gateway/client.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/api_gateway/client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1,DNS:ritm-sso-api-gateway-client")

# Копируем CA сертификат для PostgreSQL и Redis
cp certs/http_server/ca.crt certs/postgres/ca.crt
cp certs/http_server/ca.crt certs/redis/ca.crt

# Генерация сертификатов PostgreSQL
echo "Generating PostgreSQL certificates..."
openssl genrsa -out certs/postgres/server.key 4096
openssl req -new -key certs/postgres/server.key -out certs/postgres/server.csr -subj "/CN=ritm-sso-postgres" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in certs/postgres/server.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/postgres/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация клиентского сертификата PostgreSQL
echo "Generating PostgreSQL client certificate..."
openssl genrsa -out certs/postgres/client.key 4096
openssl req -new -key certs/postgres/client.key -out certs/postgres/client.csr -subj "/CN=ritm-sso-postgres-client" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in certs/postgres/client.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/postgres/client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация сертификатов Redis
echo "Generating Redis certificates..."
openssl genrsa -out certs/redis/server.key 4096
openssl req -new -key certs/redis/server.key -out certs/redis/server.csr -subj "/CN=ritm-sso-redis" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in certs/redis/server.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/redis/server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Генерация клиентского сертификата Redis
echo "Generating Redis client certificate..."
openssl genrsa -out certs/redis/client.key 4096
openssl req -new -key certs/redis/client.key -out certs/redis/client.csr -subj "/CN=ritm-sso-redis-client" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
openssl x509 -req -in certs/redis/client.csr -CA certs/http_server/ca.crt -CAkey certs/http_server/ca.key -CAcreateserial -out certs/redis/client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Установка правильных прав доступа
echo "Setting correct permissions..."
find certs -type f -name "*.key" -exec chmod 600 {} \;
find certs -type f -name "*.crt" -exec chmod 644 {} \;
find certs -type f -name "*.pem" -exec chmod 600 {} \;
find certs -type f -name "*.csr" -exec chmod 644 {} \;

echo "Certificate generation completed successfully!"
