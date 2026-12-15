#!/bin/sh
# Instala o `osamu` (a CLI e o runner) a partir das Releases do GitHub.
#
#   curl -fsSL https://SUA-TELA/install.sh | sh
#
# Variáveis opcionais:
#   OSAMU_VERSION      uma versão (ex.: v0.3.0). Padrão: a última release
#   OSAMU_INSTALL_DIR  onde instalar. Padrão: ~/.local/bin (não usa sudo)
#   OSAMU_REPO         dono/repositório no GitHub. Padrão: eduahcb/osamu
#   OSAMU_DOWNLOAD_URL endereço de onde baixar os arquivos (para espelhos e testes)
#
# Não edita o seu .zshrc ou .bashrc: se a pasta não estiver no PATH, só avisa.

# Tudo dentro de uma função: se o download for cortado no meio, nada roda pela metade.
main() {
	set -eu

	repo="${OSAMU_REPO:-eduahcb/osamu}"
	dir="${OSAMU_INSTALL_DIR:-$HOME/.local/bin}"

	case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) fail "unsupported system: $(uname -s). Osamu has binaries for macOS and Linux." ;;
	esac
	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "unsupported architecture: $(uname -m). Osamu has binaries for amd64 and arm64." ;;
	esac

	if [ -n "${OSAMU_DOWNLOAD_URL:-}" ]; then
		base="${OSAMU_DOWNLOAD_URL%/}"
	elif [ -n "${OSAMU_VERSION:-}" ]; then
		base="https://github.com/$repo/releases/download/$OSAMU_VERSION"
	else
		base="https://github.com/$repo/releases/latest/download"
	fi

	file="osamu_${os}_${arch}.tar.gz"
	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT

	say "downloading $file"
	download "$base/$file" "$tmp/$file"
	download "$base/checksums.txt" "$tmp/checksums.txt"

	say "checking the checksum"
	want="$(grep " $file\$" "$tmp/checksums.txt" | cut -d' ' -f1)"
	[ -n "$want" ] || fail "$file is not in checksums.txt"
	got="$(checksum "$tmp/$file")"
	[ "$want" = "$got" ] || fail "checksum mismatch for $file (expected $want, got $got)"

	tar -xzf "$tmp/$file" -C "$tmp" osamu
	mkdir -p "$dir"
	# Copia para um nome temporário e renomeia: não deixa um binário pela metade se um osamu estiver rodando.
	cp "$tmp/osamu" "$dir/.osamu.new"
	chmod 755 "$dir/.osamu.new"
	mv -f "$dir/.osamu.new" "$dir/osamu"

	say "installed $("$dir/osamu" --version) in $dir/osamu"
	case ":$PATH:" in
	*":$dir:"*) ;;
	*)
		say "$dir is not in your PATH. Add this to your shell profile:"
		printf '\n    export PATH="%s:$PATH"\n\n' "$dir"
		;;
	esac
	say "next: osamu login --server <your server>, then osamu project add inside a clone"
}

say() { printf 'osamu: %s\n' "$*"; }
fail() {
	printf 'osamu: %s\n' "$*" >&2
	exit 1
}

download() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2" || fail "could not download $1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q "$1" -O "$2" || fail "could not download $1"
	else
		fail "curl or wget is required"
	fi
}

checksum() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d' ' -f1
	else
		fail "sha256sum or shasum is required"
	fi
}

main "$@"
