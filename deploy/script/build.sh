#!/usr/bin/env bash
source "$(dirname "$0")/local-common.sh" "$@"
lock_deploy
for service in "${services[@]}"; do
  select_service "$service"
  build_one
done
echo "编译完成 $state/bin"
