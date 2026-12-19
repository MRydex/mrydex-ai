#!/bin/sh
# Baja el binario de mrydex-ai de su release de GitHub, lo verifica contra su SHA-256 y lo deja en
# ~/.mrydex-ai/bin. No instala nada más: al final dice el comando para instalar las skills.
#
#   curl -fsSL https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.sh | sh
#
# MRYDEX_AI_VERSION elige una versión (sin la "v"); sin ella, la del último release.
set -eu

name="mrydex-ai"
releases="${MRYDEX_AI_RELEASE_URL:-https://github.com/MRydex/$name/releases/download}"
version_url="${MRYDEX_AI_VERSION_URL:-https://github.com/MRydex/$name/releases/latest/download/package.json}"
bin_dir="${MRYDEX_AI_HOME:-$HOME/.mrydex-ai}/bin"

fail() {
  echo "$name: $1" >&2
  exit 1
}

fetch() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then
    # Un release copiado a una carpeta (file://) lo lee curl; wget no
    case "$1" in
      file://*) fail "para instalar desde file:// hace falta curl" ;;
    esac
    wget -q -O "$2" "$1"
  else
    fail "hace falta curl o wget"
  fi
}

case "$(uname -s)" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *) fail "no hay binario para $(uname -s). En Windows: install.ps1" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) fail "no hay binario para $(uname -m)" ;;
esac

# La limpieza se arma antes de crear nada: una señal en cualquier momento no deja restos
work=""
staged=""
trap '[ -z "$work" ] || rm -rf "$work"; [ -z "$staged" ] || rm -f "$staged"' EXIT
# Una señal corta el script (y pasa por la limpieza de EXIT): sin esto seguiría después del trap
trap 'exit 130' INT
trap 'exit 143' TERM
work="$(mktemp -d)"

version="${MRYDEX_AI_VERSION:-}"
if [ -z "$version" ]; then
  fetch "$version_url" "$work/package.json" || fail "no se pudo leer la última versión ($version_url)"
  version="$(sed -n 's/^ *"version": *"\([0-9][0-9.]*\)".*/\1/p' "$work/package.json" | head -n 1)"
fi
# El valor viene de la red o del entorno y termina en una URL y en la terminal: solo un número de versión
case "$version" in
  "" | *[!0-9.]*) fail "versión inválida: '$version'" ;;
esac

asset="${name}_${version}_${os}_${arch}"
fetch "$releases/v$version/$asset" "$work/$asset" || fail "el release v$version no trae $asset"
fetch "$releases/v$version/checksums.txt" "$work/checksums.txt" || fail "el release v$version no trae checksums.txt"

expected="$(awk -v file="$asset" '$2 == file || $2 == "*" file { print $1; exit }' "$work/checksums.txt")"
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$work/$asset" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  actual="$(shasum -a 256 "$work/$asset" | awk '{ print $1 }')"
else
  fail "hace falta sha256sum o shasum para verificar el binario"
fi
[ -n "$expected" ] || fail "checksums.txt no trae $asset"
[ "$expected" = "$actual" ] || fail "el binario descargado no coincide con su SHA-256 publicado: no se instaló"

mkdir -p "$bin_dir"
chmod 755 "$work/$asset"
# Primero al lado y después un rename: si el comando está corriendo, no queda un archivo a medias
staged="$bin_dir/$name.tmp.$$"
cp "$work/$asset" "$staged"
# Se comprueba ahí (la carpeta temporal puede no dejar ejecutar) y antes de tocar el que ya está: uno que no
# corre no pisa a uno que sí
if [ "$("$staged" --version 2>/dev/null)" != "v$version" ]; then
  rm -f "$staged"
  fail "el binario de v$version no corre en esta máquina: no se instaló"
fi
mv -f "$staged" "$bin_dir/$name"

echo "$name v$version en $bin_dir/$name"
echo "Instalar las skills: $bin_dir/$name install"
case ":$PATH:" in
  *":$bin_dir:"*) ;;
  *) echo "Para escribir \"$name\" a secas, sumá $bin_dir al PATH." ;;
esac
