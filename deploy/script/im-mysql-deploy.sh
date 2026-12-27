docker run -d \
  --name im-mysql \
  --network im-dev-net \
  --restart unless-stopped \
  -p 127.0.0.1:3306:3306 \
  -e MYSQL_ROOT_PASSWORD=ImDevRoot123 \
  -e MYSQL_DATABASE=im \
  -e MYSQL_USER=im_dev \
  -e MYSQL_PASSWORD=ImDev123 \
  -e TZ=Asia/Shanghai \
  -v im-dev-mysql-data:/var/lib/mysql \
  mysql:8.0 \
  --character-set-server=utf8mb4 \
  --collation-server=utf8mb4_unicode_ci