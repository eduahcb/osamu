#!/bin/sh
# Testa o install.sh contra os arquivos de `goreleaser release --snapshot` (pasta dist/).
set -eu
cd "$(dirname "$0")/.."

[ -f dist/checksums.txt ] || { echo "rode antes: goreleaser release --snapshot --clean --skip=publish" >&2; exit 1; }

work="$(mktemp -d)"
port=18765
python3 -m http.server "$port" --directory dist >/dev/null 2>&1 &
server=$!
trap 'kill $server 2>/dev/null; rm -rf "$work"' EXIT
sleep 1
export OSAMU_DOWNLOAD_URL="http://127.0.0.1:$port"

# 1. Como o usuário roda: pelo pipe, sem sudo e sem tocar no PATH.
OSAMU_INSTALL_DIR="$work/bin" sh <internal/server/clidist/install.sh
"$work/bin/osamu" --version | grep -q "osamu version" || { echo "o binário instalado não roda" >&2; exit 1; }

# 2. Arquivo adulterado: o checksum tem de recusar e nada pode ser instalado.
mkdir "$work/bad" && cp dist/*.tar.gz dist/checksums.txt "$work/bad/"
for f in "$work"/bad/*.tar.gz; do printf 'x' >>"$f"; done
python3 -m http.server $((port + 1)) --directory "$work/bad" >/dev/null 2>&1 &
bad=$!
trap 'kill $server $bad 2>/dev/null; rm -rf "$work"' EXIT
sleep 1
if OSAMU_DOWNLOAD_URL="http://127.0.0.1:$((port + 1))" OSAMU_INSTALL_DIR="$work/bad-bin" sh <internal/server/clidist/install.sh 2>"$work/err"; then
	echo "o install.sh aceitou um arquivo adulterado" >&2
	exit 1
fi
grep -q "checksum mismatch" "$work/err" || { echo "esperava 'checksum mismatch':" >&2; cat "$work/err" >&2; exit 1; }
[ ! -e "$work/bad-bin/osamu" ] || { echo "instalou mesmo com o checksum errado" >&2; exit 1; }

# 3. Servidor fora do ar: erro claro, não um binário vazio.
if OSAMU_DOWNLOAD_URL="http://127.0.0.1:1" OSAMU_INSTALL_DIR="$work/none" sh <internal/server/clidist/install.sh 2>"$work/err"; then
	echo "o install.sh passou sem conseguir baixar" >&2
	exit 1
fi
grep -q "could not download" "$work/err" || { echo "esperava 'could not download'" >&2; exit 1; }

echo "install.sh: ok"
