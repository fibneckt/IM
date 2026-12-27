#!/usr/bin/env bash
# Linux 本地部署。各入口均可从任意工作目录执行。
set -euo pipefail
umask 077
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)
cd "$ROOT"
state=${IM_STATE_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}/im/$(printf %s "$ROOT" | cksum | cut -d' ' -f1)}
mkdir -p "$state"/{bin,log,run}
state=$(cd "$state" && pwd -P)
all=(user-rpc user-api social-rpc im-rpc social-api im-ws task-mq)
services=()
if (( $# == 0 )) || [[ $* == all ]]; then
  services=("${all[@]}")
else
  for name in "$@"; do
    [[ " ${all[*]} " == *" $name "* && $name != *" "* ]] || {
      echo "可选服务: all ${all[*]}" >&2; exit 2
    }
  done
  for name in "${all[@]}"; do
    [[ " $* " != *" $name "* ]] || services+=("$name")
  done
fi

lock_deploy() {
  exec 9>"$state/run/deploy.lock"
  flock -n 9 || { echo "另一个部署操作正在执行" >&2; exit 1; }
}

select_service() {
  name=$1
  app=${name%-*}
  kind=${name#*-}
  pkg="./apps/$app/$kind"
  cfg="$pkg/etc/dev/$app.yaml"
  if [[ $name == im-rpc ]]; then cfg="$pkg/etc/im.yaml"; fi
  bin="$state/bin/$name"
  log="$state/log/$name.log"
  pidfile="$state/run/$name.pid"
}

read_port() {
  port=
  if [[ $name != task-mq ]]; then
    port=$(awk '/^(ListenOn|Port):/ {sub(/.*:/,"",$2); print $2; exit}' "$cfg")
    [[ $port =~ ^[0-9]+$ ]] || { echo "无法读取 $cfg 的端口" >&2; exit 1; }
  fi
}

build_one() {
  [[ -f $cfg ]] || { echo "缺少 $cfg" >&2; exit 1; }
  echo "编译 $name"
  go build -mod=readonly -o "$bin.new" "$pkg"
  mv -f "$bin.new" "$bin"
}

running() {
  [[ -s $pidfile ]] && read -r pid < "$pidfile" && [[ $pid =~ ^[1-9][0-9]*$ ]] || return 1
  local exe
  exe=$(readlink "/proc/$pid/exe") || return 1
  [[ $exe == "$bin" || $exe == "$bin (deleted)" ]]
}

listening() {
  (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null
}
