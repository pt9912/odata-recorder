#!/bin/sh
# SPEC-104 vergleicht beide Migrationen einschließlich Generatorkopf.
set -eu

[ "$#" -eq 3 ] || { echo "Aufruf: migration-check.sh <DDL v1> <DDL v2> <Migrationsverzeichnis>" >&2; exit 2; }
dir=$3
eins=$dir/0001_init.sql
zwei=$dir/0002_workspace_links.sql
for ddl in "$1" "$2"; do
  [ -f "$ddl" ] || { echo "migration-check: erzeugtes DDL $ddl fehlt" >&2; exit 2; }
done
for migration in "$eins" "$zwei"; do
  [ -f "$migration" ] || { echo "migration-check: Migration $migration fehlt" >&2; exit 2; }
done

rc=0
for f in "$dir"/*.sql "$dir"/.*.sql "$dir"/.sql; do
  [ -f "$f" ] || continue
  [ "$f" = "$eins" ] || [ "$f" = "$zwei" ] || {
    echo "migration-check: $f ist ungeprüft"
    rc=1
  }
done

vergleich() {
  if ! cmp -s "$1" "$2"; then
    echo "migration-check: $3 weicht vom erzeugten DDL ab"
    diff "$1" "$2" | head -20
    rc=1
  fi
}

vergleich "$1" "$eins" 0001_init.sql
folge=$(mktemp)
trap 'rm -f "$folge"' EXIT
{
  head -n 4 "$zwei"
  sed '1,4d; /^CREATE INDEX/,$d' "$eins"
  tail -n +5 "$zwei"
  sed -n '/^CREATE INDEX/,$p' "$eins"
} > "$folge"
vergleich "$2" "$folge" 0002_workspace_links.sql
[ "$rc" -ne 0 ] || echo "migration-check: ok"
exit "$rc"
