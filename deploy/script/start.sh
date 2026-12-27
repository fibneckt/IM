#!/usr/bin/env bash
# ./start.sh [all|user-rpc user-api ...]，默认先编译，再按依赖顺序启动。
source "$(dirname "$0")/local-common.sh" "$@"
lock_deploy
echo "日志目录 $state/log"
pending=()
for service in "${services[@]}"; do
  select_service "$service"
  if running; then echo "$name 已运行，跳过"; continue; fi
  read_port
  if [[ -n $port ]] && listening "$port"; then
    echo "$name 端口 $port 已占用，请先检查旧进程" >&2
    exit 1
  fi
  build_one
  pending+=("$name")
done

for service in "${pending[@]}"; do
  select_service "$service"
  read_port
  printf '\n--- %s ---\n' "$(date -Is)" >> "$log"
  nohup "$bin" -f "$cfg" </dev/null >>"$log" 2>&1 9>&- &
  pid=$!
  echo "$pid" > "$pidfile"
  ready=false
  for ((i=0; i<60; i++)); do
    sleep 0.5
    running || break
    if [[ -n $port ]]; then
      listening "$port" || continue
    elif (( i < 5 )); then
      continue
    fi
    ready=true
    break
  done
  if [[ $ready != true ]]; then
    echo "$name 退出或启动超时，请检查 $log。已启动的进程保留，可用 stop.sh 停止。" >&2
    tail -n 12 "$log" >&2
    exit 1
  fi
  echo "$name PID=$pid ${port:+监听 $port}"
done
