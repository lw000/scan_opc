cd d:/work/go_work/src/scan_opc

# 1. 生成私钥
openssl genrsa -out client_key.pem 2048

# 2. 生成自签名证书（使用同一个私钥）
openssl req -new -x509 -key client_key.pem -out client_cert.pem -days 365 -subj "/CN=OPCUAClient"

# 3. 转换为 PKCS8 格式
openssl pkcs8 -topk8 -in client_key.pem -out client_key_pkcs8.pem -nocrypt

# 4. 验证匹配
openssl x509 -in client_cert.pem -noout -modulus | openssl md5
openssl rsa -in client_key_pkcs8.pem -pubout 2>&1 | openssl md5
