#!/usr/bin/env bash
source "$(dirname "$0")/local-common.sh" "$@"
echo "日志目录 $state/log"
for service in "${services[@]}"; do
  select_service "$service"
  if running; then
    read_port
    if [[ -z $port ]]; then
      echo "$name PID=$pid 消费进程运行中"
    elif listening "$port"; then
      echo "$name PID=$pid 端口 $port 可连接"
    else
      echo "$name PID=$pid 端口 $port 尚未就绪"
    fi
  else
    echo "$name 未由脚本运行"
  fi
done
