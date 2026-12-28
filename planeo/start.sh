#!/usr/bin/env bash
set -euo pipefail
umask 077
here="$(cd "$(dirname "$0")" && pwd)"
root="${PLANEO_HOME:-$HOME/.planeo-alma}"
[[ "$root" = /* && "$root" != / ]] || { echo "Use a private absolute PLANEO_HOME" >&2; exit 1; }
for cmd in git go python3 hc node; do command -v "$cmd" >/dev/null || { echo "Missing $cmd. See planeo/README.md"; exit 1; }; done
node -e 'process.exit(Number(process.versions.node.split(".")[0]) < 22 ? 1 : 0)'
python3 -c 'import sys; sys.exit(sys.version_info < (3, 11))'
[[ ! -L "$root" ]] || exit 1
if [[ -e "$root" ]]; then
  python3 "$here/lab.py" --root "$root" resume
else
  python3 "$here/lab.py" --root "$root" init
fi
export PLANEO_KIT="$here/kit"
(cd "$here/../desktop-native" && go build -o "$root/alma" .)
if [[ "${1:-}" = --check ]]; then
  python3 "$here/lab.py" --root "$root" check
else
  exec "$root/alma" --planeo "$root"
fi
