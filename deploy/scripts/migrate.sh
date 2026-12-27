#!/bin/sh
set -eu

host="${DB_HOST:-mysql}"
port="${DB_PORT:-3306}"
user="${DB_USER:-sandbox}"
password="${DB_PASSWORD:-sandbox}"
database="${DB_NAME:-sandbox_runner}"
export MYSQL_PWD="$password"

until mysqladmin ping -h "$host" -P "$port" -u "$user" --silent; do
  sleep 2
done

mysql -h "$host" -P "$port" -u "$user" "$database" <<'SQL'
CREATE TABLE IF NOT EXISTS schema_migrations (
  version VARCHAR(255) NOT NULL PRIMARY KEY,
  applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
SQL

for file in /migrations/*.up.sql; do
  [ -e "$file" ] || continue
  version=$(basename "$file" .up.sql)
  applied=$(mysql -N -B -h "$host" -P "$port" -u "$user" "$database" -e "SELECT COUNT(*) FROM schema_migrations WHERE version = '$version'")
  if [ "$applied" = "0" ]; then
    echo "Applying migration $version"
    mysql -h "$host" -P "$port" -u "$user" "$database" < "$file"
    mysql -h "$host" -P "$port" -u "$user" "$database" -e "INSERT INTO schema_migrations (version) VALUES ('$version')"
  fi
done

echo "Migrations up to date"
