#!/usr/bin/env bash
set -euo pipefail
umask 077
dir=$(realpath -e "${1:?usage: deploy.sh DEPLOYMENT_DIR PROJECT [REVISION]}")
project=${2:?missing Compose project}
revision=$(git rev-parse --verify --end-of-options "${3:-HEAD}^{commit}")
compose=(docker compose -p "$project" -f "$dir/compose.yaml" --env-file "$dir/.env")
exec 9<"$dir"
flock -n 9 || { echo "Deployment already running" >&2; exit 1; }
id=$("${compose[@]}" ps -q every)
image="$project-every"
inspect() { docker inspect -f "$1" "$id"; }
[[ -n "$id" && "$id" != *$'\n'* &&
   $(inspect '{{index .Config.Labels "com.docker.compose.project.config_files"}}') == "$dir/compose.yaml" &&
   $(inspect '{{.Config.Image}}') == "$image" &&
   $(inspect '{{range .Mounts}}{{if eq .Destination "/data"}}{{.Name}}{{end}}{{end}}') == "${project}_data" ]] ||
   { echo "Expected one running Every service with matching configuration and volume" >&2; exit 1; }
old=$(inspect '{{.Image}}')
check() {
    local port
    port=$("${compose[@]}" port every 8787)
    [[ "$port" =~ ^127\.0\.0\.1:[0-9]+$ ]] || exit 1
    curl -fsS --max-time 3 --retry 5 --retry-connrefused "http://$port/" -o /dev/null
}
check
git archive "$revision" | docker build -t "$image:$revision" -
backup="$dir/../$project-backups"
mkdir -p "$backup"
[[ $(stat -c %a "$backup") == 700 && -O "$backup" ]] || { echo "Backup directory must be private (0700)" >&2; exit 1; }
dest=$(mktemp -d "$backup/$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX")
docker tag "$old" "$image:previous"
recover() {
    echo "Deploy failed. Restarting previous image. Backup directory $dest" >&2
    docker tag "$old" "$image"
    "${compose[@]}" up -d --no-deps --no-build --pull never every
    check
}
trap recover EXIT
"${compose[@]}" stop every
docker cp "$id:/data/." - | tar -xf - -C "$dest"
test -s "$dest/every.db"
docker tag "$image:$revision" "$image"
"${compose[@]}" up -d --no-deps --no-build --pull never every
[[ $(docker inspect -f '{{.Image}}' "$("${compose[@]}" ps -q every)") == $(docker image inspect -f '{{.Id}}' "$image:$revision") ]]
check
trap - EXIT
echo "Deployed $revision. Backup saved in $dest"
