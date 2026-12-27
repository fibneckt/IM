docker run -d \
  --name im-redis \
  --network im-dev-net \
  --restart unless-stopped \
  -p 127.0.0.1:6379:6379 \
  -v im-dev-redis-data:/data \
  redis:7.2 \
  redis-server --appendonly yes