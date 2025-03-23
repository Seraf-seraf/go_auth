В этом руководстве описывается процесс создания и настройки TLS-соединения для Redis с использованием самоподписанных сертификатов.

1. Генерация корневого (CA) ключа и сертификата
	```shell
	openssl genrsa -out ca.key 4096
	openssl req -x509 -new -nodes -key ca.key -sha256 -days 3650 -out ca.crt -subj "/CN=localhost_ca" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
	```
 
2. Генерация серверного ключа и CSR (запрос на сертификат)
	```shell
	openssl genrsa -out server.key 2048
	openssl req -new -key server.key -out server.csr -subj "/CN=localhost" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
	```
 
3. Подписываем серверный сертификат с CA
	```shell
	openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")
	```
 
4. Генерация клиентского ключа и CSR
	```shell
	openssl genrsa -out client.key 2048
	openssl req -new -key client.key -out client.csr -subj "/CN=localhost" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
	```

5. Подписываем клиентский сертификат с CA
	```shell
	openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")
	```

## Итоговые файлы:
1. **ca.key** — приватный ключ для CA.
2. **ca.crt** — самоподписанный сертификат CA.
3. **server.key** — приватный ключ для сервера.
4. **server.csr** — запрос на сертификат для сервера.
5. **server.crt** — подписанный сертификат для сервера.
6. **client.key** — приватный ключ для клиента.
7. **client.csr** — запрос на сертификат для клиента.
8. **client.crt** — подписанный сертификат для клиента.

Эти сертификаты и ключи можно использовать для настройки защищенного TLS-соединения между сервером и клиентом, используя как DNS, так и IP-адрес в SAN.
