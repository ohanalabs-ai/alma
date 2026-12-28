#!/usr/bin/env bash
set -euo pipefail
umask 077
here="$(cd "$(dirname "$0")" && pwd)"
root="${PLANEO_HOME:-$HOME/.planeo-alma}"
case "${1:-}" in
  --check|'') ;;
  *) echo "Usage: bash planeo/start.sh [--check]" >&2; exit 2 ;;
esac
echo "[1/3] Checking the local tools and Herdr seats in $root"
[[ "$root" = /* && "$root" != / ]] || { echo "Use a private absolute PLANEO_HOME" >&2; exit 1; }
for cmd in git go python3 hc node; do command -v "$cmd" >/dev/null || { echo "Missing $cmd. See planeo/README.md"; exit 1; }; done
node -e 'process.exit(Number(process.versions.node.split(".")[0]) < 22 ? 1 : 0)' || { echo "Install Node 22 or newer." >&2; exit 1; }
python3 -c 'import sys; sys.exit(sys.version_info < (3, 11))' || { echo "Install Python 3.11 or newer." >&2; exit 1; }
[[ ! -L "$root" ]] || { echo "PLANEO_HOME cannot point to a symbolic link." >&2; exit 1; }
if [[ -e "$root" ]]; then
  [[ -f "$root/pilot.json" ]] || { echo "This folder has no pilot.json. Set PLANEO_HOME to a new, short path." >&2; exit 1; }
  python3 "$here/lab.py" --root "$root" resume
else
  python3 "$here/lab.py" --root "$root" init
fi
export PLANEO_KIT="$here/kit"
echo "[2/3] Building the desktop. The first Go build can take several minutes."
(cd "$here/../desktop-native" && go build -v -buildvcs=false -o "$root/alma" .)
if [[ "${1:-}" = --check ]]; then
  echo "[3/3] Verifying the 11 Herdr terminals and 16 worktrees."
  python3 "$here/lab.py" --root "$root" check
  echo "Planeo Alma is ready. Run bash planeo/start.sh to open the desktop."
else
  echo "[3/3] Opening Planeo Alma. This terminal stays attached until the desktop closes."
  exec "$root/alma" --planeo "$root"
fi
