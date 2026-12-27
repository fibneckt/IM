#!/usr/bin/env bash
source "$(dirname "$0")/local-common.sh" "$@"
lock_deploy
failed=0
for ((i=${#services[@]}-1; i>=0; i--)); do
  select_service "${services[i]}"
  if ! running; then echo "$name 未由脚本运行"; continue; fi
  kill -TERM "$pid" || { failed=1; continue; }
  for ((j=0; j<40; j++)); do
    running || break
    sleep 0.5
  done
  if running; then
    echo "$name PID=$pid 停止超时，请检查 $log" >&2
    failed=1
  else
    rm -f "$pidfile"
    echo "$name 已停止"
  fi
done
exit "$failed"
