#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo_root"

env_file="$HOME/.social-sandbox-backend-test.env"
profile_marker='# social-sandbox-backend-test environment'
printf '%s\n' 'export VITE_API_URL=http://localhost:8081' >"$env_file"
profile=""
for candidate in "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
  if [ -f "$candidate" ]; then profile="$candidate"; break; fi
done
if [ -z "$profile" ]; then profile="$HOME/.profile"; : >"$profile"; fi
for shell_profile in "$profile" "$HOME/.bashrc"; do
  touch "$shell_profile"
  if ! grep -Fqx "$profile_marker" "$shell_profile"; then
    { printf '\n%s\n' "$profile_marker"; printf '[ -f "%s" ] && . "%s"\n' "$env_file" "$env_file"; } >>"$shell_profile"
  fi
done
export VITE_API_URL=http://localhost:8081

log_step() {
  printf '[startup] %s\n' "$1"
}

log_step "Installing frontend dependencies"
npm install --no-save --package-lock=false

if [ ! -x .venv/bin/python ]; then
  log_step "Creating Python virtual environment"
  python3 -m venv .venv
fi

log_step "Installing backend dependencies"
.venv/bin/pip install -r requirements.txt

log_step "Running frontend tests"
npm test

vite_config="$repo_root/.air/cloud/vite.air.config.mjs"
cat >"$vite_config" <<EOF
import { mergeConfig } from 'vite';
import baseConfig from '${repo_root}/vite.config.ts';

export default mergeConfig(baseConfig, { server: { allowedHosts: true } });
EOF

log_step "Building frontend"
npm run build

log_step "Starting backend"
nohup .venv/bin/python -m uvicorn backend.main:app --host 0.0.0.0 --port 8081 \
  >/tmp/social-sandbox-backend.log 2>&1 &

log_step "Starting frontend"
nohup npm run start:frontend -- --config "$vite_config" \
  >/tmp/social-sandbox-frontend.log 2>&1 &

healthcheck() {
  log_step "Waiting for backend health endpoint"
  until curl -fsS http://localhost:8081/api/health | grep -q '"status":"ok"'; do
    sleep 2
  done

  log_step "Waiting for frontend HTTP response"
  until curl -fsS -H 'Host: forwarded.example.test' http://localhost:5173/ | grep -q 'AIRC-506 Wrong Backend Repro'; do
    sleep 2
  done

  log_step "Healthcheck passed"
}

if [ "${AIR_STARTUP_MODE:-}" = warmup ]; then
  healthcheck
fi
