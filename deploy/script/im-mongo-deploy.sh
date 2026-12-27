docker run -d \
  --name im-mongo \
  --network im-dev-net \
  --restart unless-stopped \
  -p 127.0.0.1:27017:27017 \
  -e MONGO_INITDB_ROOT_USERNAME=root \
  -e MONGO_INITDB_ROOT_PASSWORD=ImMongoDev123 \
  -v im-dev-mongo-data:/data/db \
  mongo:7.0