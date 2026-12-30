#!/usr/bin/env bash
# Creates the secrets docker-compose.yml needs: .env, the Casdoor signing key
# and the config files under data/. Safe to run again: it stops if .env exists.
#
#   MODELHUB_PORTAL_URL=https://hub.example.com OPENAI_API_KEY=... scripts/setup-compose.sh
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -e .env ]; then
    echo ".env already exists. Remove it, and the volumes under data/, to start again." >&2
    exit 1
fi
for tool in openssl python3 ssh-keygen; do
    command -v "$tool" >/dev/null || { echo "$tool is required" >&2; exit 1; }
done

umask 077
secret() { openssl rand -hex 32; }

export ADMIN_PASSWORD="${ADMIN_PASSWORD:-$(openssl rand -base64 18)}"
if command -v htpasswd >/dev/null; then
    ADMIN_PASSWORD_HASH=$(printf '%s' "$ADMIN_PASSWORD" | htpasswd -niBC 12 root | cut -d: -f2)
else
    ADMIN_PASSWORD_HASH=$(printf '%s' "$ADMIN_PASSWORD" | docker run --rm -i docker.io/library/httpd:2.4-alpine htpasswd -niBC 12 root | cut -d: -f2)
fi
[ -n "$ADMIN_PASSWORD_HASH" ] || { echo "could not hash the administrator password" >&2; exit 1; }
export ADMIN_PASSWORD_HASH
export MODELHUB_PORTAL_URL="${MODELHUB_PORTAL_URL:-http://localhost:8090}"
export MODELHUB_SERVER_PUBLIC_DOMAIN="${MODELHUB_SERVER_PUBLIC_DOMAIN:-http://localhost:8080}"
export MODELHUB_SERVER_CASDOOR_CLIENT_ID MODELHUB_SERVER_CASDOOR_CLIENT_SECRET MODELHUB_SERVER_GITALY_TOKEN
export GITLAB_SHELL_SECRET MEMMACHINE_DB_PASSWORD NEO4J_PASSWORD
MODELHUB_SERVER_CASDOOR_CLIENT_ID=$(openssl rand -hex 10)
MODELHUB_SERVER_CASDOOR_CLIENT_SECRET=$(secret)
MODELHUB_SERVER_GITALY_TOKEN=$(secret)
GITLAB_SHELL_SECRET=$(secret)
MEMMACHINE_DB_PASSWORD=$(secret)
NEO4J_PASSWORD=$(secret)

# Key pair Casdoor signs its tokens with.
openssl req -x509 -newkey rsa:4096 -nodes -sha256 -days 3650 -subj "/CN=ModelHub" \
    -keyout data/casdoor/token_jwt_key.key -out data/casdoor/token_jwt_key.pem 2>/dev/null

mkdir -p data/gitaly data/gitlab-shell/config/keys
printf '%s' "$GITLAB_SHELL_SECRET" > data/gitlab-shell/config/.gitlab_shell_secret
[ -e data/gitlab-shell/config/keys/ssh_host_ed25519_key ] ||
    ssh-keygen -q -t ed25519 -N '' -f data/gitlab-shell/config/keys/ssh_host_ed25519_key
cat > data/gitlab-shell/config/config.yml <<'EOF'
user: git
gitlab_url: "http://api:8080"
http_settings:
  self_signed_cert: false
secret_file: /srv/gitlab-shell/.gitlab_shell_secret
log_file: /srv/gitlab-shell/logs/gitlab-shell.log
log_level: INFO
sshd:
  listen: "[::]:2222"
  host_key_files:
    - /srv/gitlab-shell/keys/ssh_host_ed25519_key
EOF

python3 -I - <<'EOF'
import json, os

env = os.environ

def render(source, target, values):
    text = open(source, encoding="utf-8").read()
    for name, value in values.items():
        text = text.replace(name, value)
    with open(target, "w", encoding="utf-8") as f:
        f.write(text)

def in_json(value):
    return json.dumps(value)[1:-1]

server = env["MODELHUB_SERVER_PUBLIC_DOMAIN"].rstrip("/")
render("data/casdoor/conf/init_data.template.json", "data/casdoor/conf/init_data.json", {
    "_SERVER_PROTOCOL://_SERVER_DOMAIN:_SERVER_PORT": in_json(server),
    "_PORTAL_URL": in_json(env["MODELHUB_PORTAL_URL"].rstrip("/")),
    "_CASDOOR_CLIENT_ID": env["MODELHUB_SERVER_CASDOOR_CLIENT_ID"],
    "_CASDOOR_CLIENT_SECRET": env["MODELHUB_SERVER_CASDOOR_CLIENT_SECRET"],
    "_CASDOOR_CERTIFICATE": in_json(open("data/casdoor/token_jwt_key.pem").read()),
    "_CASDOOR_PRIVATE_KEY": in_json(open("data/casdoor/token_jwt_key.key").read()),
    "_ADMIN_PASSWORD_HASH": in_json(env["ADMIN_PASSWORD_HASH"]),
})
render("data/gitaly.config.template.toml", "data/gitaly/gitaly.config.toml", {
    "_GITALY_TOKEN": env["MODELHUB_SERVER_GITALY_TOKEN"],
    "_GITLAB_SHELL_SECRET": env["GITLAB_SHELL_SECRET"],
})
render("data/memmachine/configuration.template.yml", "data/memmachine/configuration.yml", {
    "_MEMMACHINE_DB_PASSWORD": env["MEMMACHINE_DB_PASSWORD"],
    "_NEO4J_PASSWORD": env["NEO4J_PASSWORD"],
    "_OPENAI_API_KEY": env.get("OPENAI_API_KEY", ""),
})
EOF
rm data/casdoor/token_jwt_key.key

# The containers do not all run as root, so they must be able to read these.
# The closed parent directories keep other users of this machine out.
chmod 700 data/casdoor data/gitaly data/gitlab-shell data/memmachine
chmod 755 data/casdoor/conf data/gitlab-shell/config
chmod 644 data/casdoor/conf/* data/casdoor/token_jwt_key.pem data/gitaly/gitaly.config.toml \
    data/gitlab-shell/config/config.yml data/memmachine/configuration.yml

cat > .env <<EOF
MODELHUB_PORTAL_URL=$MODELHUB_PORTAL_URL
MODELHUB_SERVER_PUBLIC_DOMAIN=$MODELHUB_SERVER_PUBLIC_DOMAIN
POSTGRES_PASSWORD=$(secret)
NATS_PASSWORD=$(secret)
MINIO_ROOT_USER=modelhub
MINIO_ROOT_PASSWORD=$(secret)
GITLAB_SHELL_SECRET=$GITLAB_SHELL_SECRET
MEMMACHINE_DB_PASSWORD=$MEMMACHINE_DB_PASSWORD
NEO4J_PASSWORD=$NEO4J_PASSWORD
MODELHUB_SERVER_API_TOKEN=$(secret)$(secret)
MODELHUB_JWT_SIGNING_KEY=$(secret)
MODELHUB_SERVER_GITALY_TOKEN=$MODELHUB_SERVER_GITALY_TOKEN
MODELHUB_SERVER_GIT_SIGNATURE_SECRET_KEY=$(secret)
MODELHUB_SERVER_MIRROR_SESSION_SECRET_KEY=$(secret)
MODELHUB_SERVER_SPACE_SESSION_SECRET_KEY=$(secret)
MODELHUB_SERVER_CASDOOR_CLIENT_ID=$MODELHUB_SERVER_CASDOOR_CLIENT_ID
MODELHUB_SERVER_CASDOOR_CLIENT_SECRET=$MODELHUB_SERVER_CASDOOR_CLIENT_SECRET
MODELHUB_CREDENTIAL_MASTER_KEY_BASE64=$(openssl rand -base64 32)
MODELHUB_CREDENTIAL_RUNTIME_SESSION_SIGNING_KEY=$(secret)
MODELHUB_AIGATEWAY_RESPONSES_ID_SECRET=$(secret)
EOF

echo "Wrote .env and the config files under data/."
echo "Casdoor administrator: root / $ADMIN_PASSWORD (not stored anywhere, so note it now)"
echo "The portal's API key must equal MODELHUB_SERVER_API_TOKEN in .env."
echo "Next: docker compose up -d"
