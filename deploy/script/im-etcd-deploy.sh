docker run -d \
  --name im-etcd \
  --network im-dev-net \
  --restart unless-stopped \
  -p 127.0.0.1:2379:2379 \
  -v im-dev-etcd-data:/etcd-data \
  quay.io/coreos/etcd:v3.5.17 \
  /usr/local/bin/etcd \
  --name im-etcd \
  --data-dir /etcd-data \
  --listen-client-urls http://0.0.0.0:2379 \
  --advertise-client-urls http://127.0.0.1:2379 \
  --listen-peer-urls http://0.0.0.0:2380 \
  --initial-advertise-peer-urls http://im-etcd:2380 \
  --initial-cluster im-etcd=http://im-etcd:2380 \
  --initial-cluster-state new