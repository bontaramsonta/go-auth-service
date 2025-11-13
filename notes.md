# Notes

## Generating keys

Keys must be in PKCS#8 PEM format. i.e starts with '-----BEGIN PRIVATE KEY-----' for private keys and '-----BEGIN PUBLIC KEY-----' for public keys. So the format of the keys are same for both RSA and ECDSA.

```sh
openssl genrsa -out private.pem 2048
openssl rsa -in private.pem -pubout -out public.pem
```
