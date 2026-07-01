#!/usr/bin/env bash
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: scripts/create-module.sh <module-name>"
  exit 1
fi

module="$1"
base="internal/modules/${module}"

mkdir -p "${base}/domain" "${base}/application" "${base}/adapter/http" "${base}/adapter/postgres"

cat > "${base}/domain/${module}.go" <<EOF
package domain
EOF

cat > "${base}/domain/repository.go" <<EOF
package domain
EOF

cat > "${base}/application/dto.go" <<EOF
package application
EOF

cat > "${base}/application/service.go" <<EOF
package application
EOF

cat > "${base}/adapter/http/handler.go" <<EOF
package http
EOF

cat > "${base}/adapter/postgres/model.go" <<EOF
package postgres
EOF

cat > "${base}/adapter/postgres/repository.go" <<EOF
package postgres
EOF

echo "created module at ${base}"
