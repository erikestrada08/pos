#!/usr/bin/env bash
# Revisión de seguridad del backend: vet, pruebas con detector de carreras,
# vulnerabilidades conocidas (govulncheck) y análisis estático (gosec).
# gosec excluye G201 (SQL con fmt.Sprintf) porque los únicos casos arman
# marcadores `?`; el último paso falla si aparece otro tipo de interpolación.
set -euo pipefail

cd "$(dirname "$0")/.."

GOVULNCHECK="golang.org/x/vuln/cmd/govulncheck@latest"
GOSEC="github.com/securego/gosec/v2/cmd/gosec@latest"
ALLOWED_SQL_BUILDERS='fmt\.Sprintf\([A-Za-z]+, database\.(Placeholders|ValueGroups)\('

step() {
  printf '\n==> %s\n' "$1"
}

step "go vet"
go vet ./...

step "go test -race"
go test -race ./...

step "govulncheck"
go run "$GOVULNCHECK" ./...

step "gosec (sin G201)"
go run "$GOSEC" -quiet -exclude=G201 ./...

step "fmt.Sprintf en los store.go solo con database.Placeholders o database.ValueGroups"
unexpected_sql_builders=$(grep -rn --include=store.go 'fmt\.Sprintf(' internal | grep -Ev "$ALLOWED_SQL_BUILDERS" || true)
if [ -n "$unexpected_sql_builders" ]; then
  echo "SQL armado con fmt.Sprintf fuera de los constructores permitidos:"
  echo "$unexpected_sql_builders"
  exit 1
fi
echo "ok"

printf '\nRevisión de seguridad completa.\n'
