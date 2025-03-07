1. Создание приватного ключа для CA:
	```shell
	openssl genpkey -algorithm RSA -out ca.key -aes256
	```

2. Создание самоподписанного сертификата для CA:
	```shell
	openssl req -key ca.key -new -x509 -out ca.crt
	```

3. Создание приватного ключа для сервера:
	```shell
	openssl genpkey -algorithm RSA -out server.key
	```

4. Создание запроса на сертификат для сервера (CSR):
	```shell
	openssl req -key server.key -new -out server.csr
	```

5. Подпись серверного сертификата с использованием CA:
	```shell
	openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt
	```

6. Создание приватного ключа для клиента:
	```shell
	openssl genpkey -algorithm RSA -out client.key
	```

7. Создание запроса на сертификат для клиента (CSR):
	```shell
	openssl req -key client.key -new -out client.csr
	```

8. Подпись клиентского сертификата с использованием CA:
	```shell
	openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt
	```

9. Итог 9 файлов:
	- ca.crt
    - ca.key
    - ca.srl
    - client.crt
    - client.csr
    - client.key
    - server.crt
    - server.csr
    - server.key

Сертификат и ключ клиента использовать при обращении к серверу.

Генерация приватного и публичного RSA ключей.
