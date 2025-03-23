1. Генерация корневого (CA) ключа и сертификата
	```shell
	openssl genrsa -out ca.key 4096
	openssl req -x509 -new -nodes -key ca.key -sha256 -days 3650 -out ca.crt \
	-subj "/CN=localhost_ca" -addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
	```

2. Генерация серверного ключа и CSR (запрос на сертификат)
	```shell
	openssl genrsa -out server.key 2048
	openssl req -new -key server.key -out server.csr -subj "/CN=localhost" \
	-addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
	```

3. Подписываем серверный сертификат с CA
	```shell
	openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
	-out server.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")
	```

4. Генерация клиентского ключа и CSR
	```shell
	openssl genrsa -out client.key 2048
	openssl req -new -key client.key -out client.csr -subj "/CN=localhost" \
	-addext "subjectAltName = DNS:localhost,IP:127.0.0.1"
	```

5. Подписываем клиентский сертификат с CA
	```shell
	openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
	-out client.crt -days 365 -sha256 -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")
	```
