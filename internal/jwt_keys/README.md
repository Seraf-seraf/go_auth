1. Генерация приватного RSA ключа:
   ```shell
   openssl genpkey -algorithm RSA -out private_key.pem -aes256
   ```
2. Генерация публичного RSA ключа из приватного ключа:
   ```shell
   openssl rsa -pubout -in private_key.pem -out public_key.pem
   ```
