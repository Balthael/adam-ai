#!/usr/bin/env bash
# Install the Adam-AI executable only. Core is a separate, interactive approval.
set -euo pipefail
umask 077
version=v0.1.6-preview.11
asset="adam-ai-${version}-linux-amd64.tar.gz"
repository=github.com/Balthael/adam-ai
# Trust anchors belong to this checkout, not to the download or a mutable "latest" URL.
archive_sha=a7cdf658e2075dc158a22286c0749a7465f050c4e649e5748f9d429bebd5c091
binary_sha=a0e58c266c10fb3ab8b88ba37e0d43cd9d144c9f89c6f8c63a6c543cda228531
previous_v016_10_sha=e30bb6d5bb23ce8e0e5cf60c80ce49129ad4e05e4d39fb0200d84b9f3488f5e9
previous_v016_9_sha=462976f7e5097ddd6f3fe1b37b00172c7698164c01fb782c815def5c0e3da43b
previous_v016_8_sha=0deabfdb0723b49e6faea8894274c96136fda7e2c826ffc6009fb105ca11c25c
previous_v016_7_sha=feed6a933797a73a98ae911714b0d5f1c396f92b94fa8fb63edafa93b448ea4c
previous_v016_6_sha=18fb22ee6bc1c9fc1d688a558755fa188a062d47f64af8b2e8287bac30cf5842
previous_v016_5_sha=9f1be506b72010e72f15498bdf99aeca4b9cbef137c013f336f52419321e7258
previous_v016_4_sha=f4af7128e28b7dec22ea846a429668ef0dc7849766b45ae760093497cf92e1e3
previous_v016_3_sha=5eb02c5e6e0057c6d7c7313e708eb556112e1d8cf54b6155a21e819a3e01d7df
previous_v016_2_sha=708ea6daad3936fc5f8692584a835425501f7f73c48f3e5905bd05fce83c3e92
previous_v016_1_sha=5837f7485969c683aac76a0f593ddd4f6a679029da316aafdeea9bb6b2e3003f
previous_v016_sha=536d653829a645a5a4d86d90a27e37a9e4e8129492a96bf4c3ea27f5b9ded74c
previous_v014_1_sha=b79b4dccb5d1e203dcc4f3faf5392bf2a37fa8834db2ca30e95b7ab5bd0c4c2d
previous_v013_1_sha=24ce0ce392207d9c3ef6fb91e944e98ea256fa7c4d610d25d693fce479aaaba7
previous_v014_sha=af8bd61608f76e5e4ac5cdb17a7cd769f0ea9df93cb736e274dea8fc9fce8671
previous_v013_sha=7932bff009af888446ccfd11814c6068aaf861cba819e94c31271343b6d5d48e
previous_v012_sha=f3bff11c12a0af5ca4532e10240c1378f9e8fa1859d0866c4c33dc3c71505a97
previous_v011_sha=3779d88925a6bec09d9204e6e3f0446eabf903457e85b3cc4faeb030f3550cab
previous_preview_sha=504f6609c77b9c7cf330e85bece4c29f7079a7ef5e75d34328f70a1c09b68b9a
previous_mvp_sha=997ff603da5bd3425e8aeafc99a18e77a4a8f6b69d7fae1454f53d9def64a097

fail() { printf 'Adam-AI: %s\n' "$*" >&2; exit 1; }
usage() { printf 'Uso: ./install.sh [--private | --local ARCHIVO.tar.gz]\n'; }
digest() { local line; line=$(sha256sum < "$1") || return 1; printf '%s' "${line%% *}"; }
source_file=
private=0
case $# in
    0) ;;
    1) case $1 in --help) usage; exit 0 ;; --private) private=1 ;; *) usage >&2; exit 2 ;; esac ;;
    2) [[ $1 == --local && -f $2 ]] || fail 'Se requiere --local y un archivo existente.'
       source_file=$2 ;;
    *) usage >&2; exit 2 ;;
esac
[[ $(uname -s) == Linux && $(uname -m) == x86_64 ]] || fail 'Plataforma no compatible; se requiere Linux amd64 (x86_64).'
[[ ${HOME:-} == /* && -d $HOME && $(realpath -e -- "$HOME") == "$HOME" ]] || fail 'HOME debe ser una ruta absoluta sin enlaces simbólicos.'
bin=$HOME/.local/bin
target=$bin/adam-ai
review_bin_mode=0
for dir in "$HOME" "$HOME/.local" "$bin"; do
    [[ ! -L $dir ]] || fail "Destino con enlace simbólico: $dir"
    if [[ ! -e $dir ]]; then mkdir -m 700 -- "$dir"; fi
    [[ -d $dir && -O $dir ]] || fail "Se requiere un directorio propio: $dir"
    mode=$(stat -c '%a' -- "$dir")
    if [[ $dir == "$bin" && $mode == 775 && $(stat -c '%a' -- "$HOME/.local") == 700 ]]; then
        # Common on Linux with private user groups. Core still needs a non-writable parent.
        review_bin_mode=1
    elif (( (8#$mode & 0022) != 0 )); then
        fail "Directorio escribible por terceros: $dir. Revisa los permisos antes de instalar."
    fi
done
# Serialize cooperating installers without leaving a lockfile or changing a profile.
exec 9<"$bin"
flock -x 9
tmp=$(mktemp -d -- "$HOME/.local/.adam-download.XXXXXXXX")
ready=
cleanup() {
    rm -rf -- "$tmp"
    if [[ -n $ready ]]; then rm -f -- "$ready"; fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
if [[ -n $source_file ]]; then
    cp -- "$source_file" "$tmp/package"
elif (( private )); then
    command -v gh >/dev/null || fail 'Se necesita GitHub CLI (gh) con acceso al repositorio privado, o un paquete con --local.'
    printf '¿Permites usar tu sesión de GitHub CLI para descargar %s de %s, versión %s? [s/N]\n' \
        "$asset" "$repository" "$version" >&2
    read -r answer && [[ $answer == s || $answer == S ]] || fail 'Sin autorización: no se ha contactado GitHub.'
    env -u GH_TOKEN -u GITHUB_TOKEN -u GH_DEBUG GH_HOST=github.com GH_PROMPT_DISABLED=1 \
        GH_NO_UPDATE_NOTIFIER=1 GH_NO_EXTENSION_UPDATE_NOTIFIER=1 \
        gh release download "$version" --repo "$repository" --pattern "$asset" --output "$tmp/package" ||
        fail "No se pudo descargar $asset. Comprueba que tu cuenta tiene acceso a la prerelease, o usa --local."
else
    env -u GH_TOKEN -u GITHUB_TOKEN curl --disable --fail --silent --show-error --location --proto '=https' --proto-redir '=https' \
        --connect-timeout 15 --max-time 180 --output "$tmp/package" \
        "https://$repository/releases/download/$version/$asset" ||
        fail 'Descarga anónima no disponible. Para un repositorio privado usa --private; para un archivo verificado, --local.'
fi
[[ $(digest "$tmp/package") == "$archive_sha" ]] || fail 'SHA-256 del paquete incorrecto; no se ha instalado.'
# Never extract the archive tree into HOME. Stage only the already authenticated executable.
tar -xzOf "$tmp/package" -- adam-ai > "$tmp/adam-ai"
[[ $(digest "$tmp/adam-ai") == "$binary_sha" ]] || fail 'SHA-256 del ejecutable incorrecto.'
chmod 700 "$tmp/adam-ai"
action=Instalado
if [[ -e $target || -L $target ]]; then
    [[ -f $target && ! -L $target && -O $target ]] || fail "Destino no válido; se conserva $target"
    case $(digest "$target") in
        "$binary_sha") if [[ -x $target ]] && (( (8#$(stat -c '%a' -- "$target") & 0022) == 0 )); then
            action='Ya instalado'
        else
            action=Actualizado
        fi ;;
        "$previous_mvp_sha"|"$previous_preview_sha"|"$previous_v011_sha"|"$previous_v012_sha"|"$previous_v013_sha"|"$previous_v013_1_sha"|"$previous_v014_sha"|"$previous_v014_1_sha"|"$previous_v016_sha"|"$previous_v016_1_sha"|"$previous_v016_2_sha"|"$previous_v016_3_sha"|"$previous_v016_4_sha"|"$previous_v016_5_sha"|"$previous_v016_6_sha"|"$previous_v016_7_sha"|"$previous_v016_8_sha"|"$previous_v016_10_sha"|"$previous_v016_9_sha") action=Actualizado ;;
        *) fail "Ejecutable anterior no reconocido; se conserva $target. Revisa su procedencia antes de moverlo." ;;
    esac
fi
if (( review_bin_mode )) && [[ $(stat -c '%a' -- "$bin") == 775 ]]; then
    # ~/.local is 700, so nobody else could reach this directory: nothing to ask.
    chmod g-w -- "$bin"
    printf 'Permisos de %s: 775 → 755, necesario para Core. Su contenido no cambia.\n' "$bin"
fi
if [[ $action != 'Ya instalado' ]]; then
    # Commit on the target filesystem even if ~/.local/bin is a separate mount.
    ready=$(mktemp -- "$bin/.adam-install.XXXXXXXX")
    install -m 700 -- "$tmp/adam-ai" "$ready"
    mv -Tf -- "$ready" "$target"
    ready=
fi
printf '%s: Adam-AI %s en %s\n' "$action" "$version" "$target"
printf '%s\n' 'Siguiente paso: ejecuta adam-ai y elige «Start installation». Una vez basta para todas tus carpetas.'
case ":${PATH:-}:" in
    *":$bin:"*) if [[ $(command -v adam-ai || :) != "$target" ]]; then
        printf 'Otro adam-ai tiene prioridad en PATH. Usa %s o antepón ~/.local/bin a PATH.\n' "$target"
    fi ;;
    *) printf '%s\n' 'Para ejecutar adam-ai, añade ~/.local/bin a PATH: export PATH="$HOME/.local/bin:$PATH"' ;;
esac
