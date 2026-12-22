#!/usr/bin/env bash
#
# build.sh — deploy produksi SewERP
#
#   Backend  : /var/www/sewerp/backend  (binary + storage_data; tanpa .env — env via ~/.sewerp.env + PM2)
#   Frontend : /var/www/sewerp/frontend/dist  (static, di-serve nginx; tanpa PM2)
#
# Env:
#   - Semua key dari backend/.env.example digabung jadi env lengkap.
#   - Kunci kripto (APP_KEK_V*, APP_ACTIVE_KEK_VERSION, APP_BLIND_INDEX_SECRET)
#     selalu mengacu ke ~/.sewerp.env (sumber persisten); backend/.env dan
#     .env.example tidak dipakai sebagai sumber/override kunci.
#   - Key internal (VITE_SENSITIVE_DATA_SECRET) di-random (32 byte base64,
#     44 karakter) HANYA jika belum ada nilai valid; nilai valid dipertahankan.
#   - Env backend disimpan di ~/.sewerp.env (mode 600, berisi `export KEY='value'`)
#     dan di-source dari ~/.bashrc. /var/www/sewerp/backend/.env DIHAPUS.
#   - Backup ~/.sewerp.env lama -> ~/.sewerp.env.bak.<timestamp> (5 terbaru disimpan).
#
# Flag:
#   --backend-only   hanya backend
#   --frontend-only  hanya frontend
#   --skip-install   lewati go mod download / bun install
#   --check          jalankan go vet ./... dan bun run typecheck (opsional, lambat)
#   --migrate        jalankan ./sewerp-migrate up sebelum restart backend
#   --env-only       hanya siapkan/update file .env tanpa build/deploy
#   --activate <email> [role]
#                    aktifkan akun (status active) dan assign role (default owner)
#                    berdasarkan email Google, lalu keluar tanpa build/deploy
#   --no-shell-env   jangan ubah ~/.bashrc (file ~/.sewerp.env tetap dibuat)
#   --no-pm2         jangan sentuh PM2
#   -h, --help       tampilkan bantuan ini
#
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
BE_SRC="$ROOT_DIR/backend"
FE_SRC="$ROOT_DIR/frontend"
DEPLOY_ROOT="/var/www/sewerp"
BE_DEPLOY="$DEPLOY_ROOT/backend"
FE_DEPLOY="$DEPLOY_ROOT/frontend"
FE_DIST="$FE_DEPLOY/dist"
BE_BIN="sewerp-app"
MIGRATE_BIN="sewerp-migrate"
BE_APP_NAME="sewerp-backend"
FE_APP_NAME="sewerp-frontend"
BE_ENV_DEPLOY="$BE_DEPLOY/.env"
FE_ENV_BUILD="$FE_SRC/.env.production"
ECOSYSTEM="$ROOT_DIR/ecosystem.config.cjs"

DO_BACKEND=1
DO_FRONTEND=1
SKIP_INSTALL=0
RUN_CHECKS=0
RUN_MIGRATE=0
ENV_ONLY=0
ACTIVATE=0
ACTIVATE_EMAIL=""
ACTIVATE_ROLE="owner"
NO_PM2=0
NO_SHELL_ENV=0
NGINX_ACTIVE=0
SHELL_ENV_CHANGED=0
TMP_DIR=""

# ---------- warna & logging ----------
if [[ -t 1 ]]; then
    C_RESET=$'\033[0m'; C_BOLD=$'\033[1m'; C_RED=$'\033[31m'
    C_GREEN=$'\033[32m'; C_YELLOW=$'\033[33m'; C_BLUE=$'\033[34m'
else
    C_RESET=""; C_BOLD=""; C_RED=""; C_GREEN=""; C_YELLOW=""; C_BLUE=""
fi

info()    { echo "${C_BLUE}ℹ${C_RESET} $*"; }
ok()      { echo "${C_GREEN}✓${C_RESET} $*"; }
warn()    { echo "${C_YELLOW}⚠${C_RESET} $*" >&2; }
section() { echo; echo "${C_BOLD}${C_BLUE}== $* ==${C_RESET}"; }
die()     { echo "${C_RED}✗${C_RESET} $*" >&2; exit 1; }

cleanup() {
    if [[ -n "${TMP_DIR:-}" && -d "$TMP_DIR" ]]; then
        rm -rf "$TMP_DIR"
    fi
}
trap cleanup EXIT
trap 'rc=$?; echo; echo "${C_RED}✗ Deploy gagal (baris $LINENO, exit $rc)${C_RESET}" >&2' ERR

usage() {
    awk 'NR > 1 { if ($0 !~ /^#/) exit; sub(/^# ?/, ""); print }' "${BASH_SOURCE[0]}"
}

# ---------- argumen ----------
while (( $# > 0 )); do
    case "$1" in
        --backend-only)  DO_FRONTEND=0 ;;
        --frontend-only) DO_BACKEND=0 ;;
        --skip-install)  SKIP_INSTALL=1 ;;
        --check)         RUN_CHECKS=1 ;;
        --migrate)       RUN_MIGRATE=1 ;;
        --env-only)      ENV_ONLY=1 ;;
        --activate)
            (( $# >= 2 )) && [[ "$2" != -* ]] || die "Pemakaian: --activate <email> [role]"
            ACTIVATE=1
            ACTIVATE_EMAIL="$2"
            shift 2
            if (( $# > 0 )) && [[ "$1" != -* ]]; then
                ACTIVATE_ROLE="$1"
                shift
            fi
            continue
            ;;
        --no-pm2)        NO_PM2=1 ;;
        --no-shell-env)  NO_SHELL_ENV=1 ;;
        -h|--help)       usage; exit 0 ;;
        *)               die "Argumen tidak dikenal: $1 (pakai --help)" ;;
    esac
    shift
done

if [[ $ACTIVATE -eq 1 ]]; then
    if [[ $ENV_ONLY -eq 1 || $RUN_MIGRATE -eq 1 || $SKIP_INSTALL -eq 1 || $RUN_CHECKS -eq 1 || $NO_PM2 -eq 1 || $NO_SHELL_ENV -eq 1 || $DO_BACKEND -eq 0 || $DO_FRONTEND -eq 0 ]]; then
        die "--activate tidak bisa digabung dengan flag deploy lain"
    fi
fi

if [[ $DO_BACKEND -eq 0 && $DO_FRONTEND -eq 0 ]]; then
    die "--backend-only dan --frontend-only tidak bisa dipakai bersamaan"
fi

# ---------- sudo helper ----------
if (( EUID == 0 )); then
    SUDO=()
else
    SUDO=(sudo)
fi

refresh_sudo() {
    if (( EUID != 0 )); then
        sudo -v || die "sudo diperlukan untuk menulis ke $DEPLOY_ROOT"
    fi
}

prune_backups() {
    local prefix="$1"
    local -a files=()
    mapfile -t files < <("${SUDO[@]}" ls -1 "$prefix"* 2>/dev/null | sort -r || true)
    local i
    for (( i = 5; i < ${#files[@]}; i++ )); do
        "${SUDO[@]}" rm -f -- "${files[$i]}"
    done
}

# ---------- preflight ----------
preflight() {
    section "Preflight"

    TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/sewerp-build.XXXXXX")"
    refresh_sudo

    local cmd
    for cmd in rsync curl python3; do
        command -v "$cmd" >/dev/null 2>&1 || die "Perintah '$cmd' tidak ditemukan"
    done

    if [[ $ENV_ONLY -eq 0 && $DO_BACKEND -eq 1 ]]; then
        command -v go >/dev/null 2>&1 || die "Go tidak ditemukan"
        [[ -f "$BE_SRC/go.mod" ]] || die "backend/go.mod tidak ditemukan"
    fi
    if [[ $ENV_ONLY -eq 0 && $DO_FRONTEND -eq 1 ]]; then
        command -v bun >/dev/null 2>&1 || die "Bun tidak ditemukan"
        [[ -f "$FE_SRC/package.json" ]] || die "frontend/package.json tidak ditemukan"
    fi

    if [[ $DO_BACKEND -eq 1 ]]; then
        [[ -f "$BE_SRC/.env" ]] || die "backend/.env tidak ditemukan"
        [[ -f "$BE_SRC/.env.example" ]] || die "backend/.env.example tidak ditemukan"
    fi
    if [[ $DO_FRONTEND -eq 1 ]]; then
        [[ -f "$FE_SRC/.env.example" ]] || die "frontend/.env.example tidak ditemukan"
    fi

    "${SUDO[@]}" mkdir -p "$BE_DEPLOY" "$FE_DEPLOY"

    if [[ -r /etc/nginx/sites-available/sewerp.conf ]]; then
        if ! grep -qE "^[[:space:]]*root[[:space:]]+${FE_DIST}/?;" /etc/nginx/sites-available/sewerp.conf; then
            warn "Root nginx tidak menunjuk ke $FE_DIST (cek /etc/nginx/sites-available/sewerp.conf)"
        fi
    else
        warn "/etc/nginx/sites-available/sewerp.conf tidak bisa dibaca; root nginx tidak diverifikasi"
    fi

    if command -v systemctl >/dev/null 2>&1 && systemctl is-active --quiet nginx; then
        NGINX_ACTIVE=1
    else
        warn "nginx tidak aktif; verifikasi HTTP via nginx akan dilewati"
    fi

    if [[ $NO_PM2 -eq 0 ]] && ! command -v pm2 >/dev/null 2>&1; then
        warn "pm2 tidak ditemukan; langkah PM2 akan dilewati"
    fi

    ok "Preflight selesai"
}

# ---------- render .env backend ----------
# Gabungan: .env.example (kerangka lengkap) + backend/.env (config) +
# ~/.sewerp.env (secret persisten). Legacy /var/www/sewerp/backend/.env tidak dibaca.
render_backend_env() {
    local out="$TMP_DIR/backend.env"
    local msg
    msg="$(python3 - "$BE_SRC/.env.example" "$BE_SRC/.env" "$HOME/.sewerp.env" "$out" <<'PY'
import base64
import os
import re
import secrets
import shlex
import sys

example_path, source_path, shell_path, out_path = sys.argv[1:5]
LINE_RE = re.compile(r'^([A-Za-z_][A-Za-z0-9_]*)=(.*)$')
KEK_RE = re.compile(r'^APP_KEK_V\d+$')


def read_map(path):
    data = {}
    if not os.path.exists(path):
        return data
    with open(path, encoding='utf-8') as fh:
        for raw in fh:
            line = raw.rstrip('\r\n')
            if line.lstrip().startswith('#'):
                continue
            m = LINE_RE.match(line)
            if m:
                data[m.group(1)] = m.group(2)
    return data


def read_shell_map(path):
    """Baca ~/.sewerp.env yang berisi baris `export KEY='value'`."""
    data = {}
    if not os.path.exists(path):
        return data
    with open(path, encoding='utf-8') as fh:
        for raw in fh:
            line = raw.strip()
            if not line or line.startswith('#') or not line.startswith('export '):
                continue
            try:
                parts = shlex.split(line)
            except ValueError:
                continue
            if len(parts) < 2 or '=' not in parts[1]:
                continue
            key, value = parts[1].split('=', 1)
            data[key] = value
    return data


def is_secret(key):
    return bool(KEK_RE.match(key)) or key == 'APP_BLIND_INDEX_SECRET'


def valid_secret(key, value):
    value = (value or '').strip()
    if not value:
        return False
    try:
        raw = base64.b64decode(value, validate=True)
    except Exception:
        return False
    if KEK_RE.match(key):
        return len(raw) == 32
    return len(raw) >= 32


def generate():
    # 32 byte acak -> base64 standar 44 karakter (sama dengan panjang contoh)
    return base64.b64encode(secrets.token_bytes(32)).decode('ascii')


with open(example_path, encoding='utf-8') as fh:
    example_lines = fh.read().splitlines()

example = read_map(example_path)
source = read_map(source_path)
shell = read_shell_map(shell_path)          # ~/.sewerp.env (sumber kunci kripto)

generated = []
ignored_secrets = []


def placeholder(key, value):
    value = (value or '').strip()
    if not value:
        return True
    return key in example and value == example[key].strip()


def pick(key):
    if is_secret(key):
        # Kunci kripto hanya mengacu ke ~/.sewerp.env; backend/.env & .env.example
        # tidak boleh meng-override atau menjadi fallback kunci.
        cand = shell.get(key)
        src_val = (source.get(key) or '').strip()
        if cand is not None and not placeholder(key, cand):
            if not valid_secret(key, cand):
                sys.stderr.write(
                    "ERROR: %s di ~/.sewerp.env bukan base64 valid (KEK wajib 32 byte, blind index >=32 byte)\n" % key
                )
                sys.exit(2)
            if src_val and not placeholder(key, src_val) and src_val != cand.strip():
                ignored_secrets.append(key)
            return cand.strip()
        generated.append(key)
        return generate()
    if key == 'APP_ACTIVE_KEK_VERSION':
        cand = shell.get(key)
        src_val = (source.get(key) or '').strip()
        if cand is not None and cand.strip():
            if src_val and src_val != cand.strip():
                ignored_secrets.append(key)
            return cand.strip()
        if src_val:
            return src_val
        if key in example:
            return example[key]
        return '1'
    if key in source:
        return source[key]
    if key in shell:
        return shell[key]
    if key in example:
        return example[key]
    return ''


order = []
seen = set()
for raw in example_lines:
    line = raw.strip()
    if line.startswith('#'):
        continue
    m = LINE_RE.match(line)
    if m:
        key = m.group(1)
        if key not in seen:
            seen.add(key)
            order.append(key)
for key in list(source.keys()) + list(shell.keys()):
    if key not in seen:
        seen.add(key)
        order.append(key)

values = {key: pick(key) for key in order}

active_ver = values.get('APP_ACTIVE_KEK_VERSION', '').strip()
active_kek_key = 'APP_KEK_V%s' % active_ver
if not active_ver.isdigit() or active_kek_key not in values:
    sys.stderr.write(
        "ERROR: APP_ACTIVE_KEK_VERSION=%s tidak cocok dengan %s di ~/.sewerp.env\n" % (active_ver, active_kek_key)
    )
    sys.exit(2)

out_lines = []
for raw in example_lines:
    line = raw.strip()
    m = LINE_RE.match(line) if not line.startswith('#') else None
    if m:
        key = m.group(1)
        out_lines.append('%s=%s' % (key, values[key]))
    else:
        out_lines.append(raw)
for key in order:
    if key not in example:
        out_lines.append('%s=%s' % (key, values[key]))

with open(out_path, 'w', encoding='utf-8') as fh:
    fh.write('\n'.join(out_lines).rstrip('\n') + '\n')

if generated:
    print('Key internal di-random: ' + ', '.join(generated))
if ignored_secrets:
    sys.stderr.write(
        'WARN: Nilai di backend/.env berbeda dari ~/.sewerp.env dan DIABAIKAN: ' + ', '.join(ignored_secrets) + '\n'
    )
PY
)"
    if [[ -n "$msg" ]]; then
        info "$msg"
    fi
    ok "Env backend siap (semua key dari .env.example)"
}

# ---------- load env tersimpan ke proses build.sh (untuk migrate & PM2) ----------
load_shell_env() {
    [[ -f "$HOME/.sewerp.env" ]] || die "~/.sewerp.env tidak ditemukan; jalankan build.sh tanpa --env-only yang dilewati"
    set -a
    # shellcheck disable=SC1090
    . "$HOME/.sewerp.env"
    set +a
}

# ---------- hapus .env di direktori deploy ----------
remove_backend_env() {
    refresh_sudo
    local removed=0
    local -a dirs=("$BE_DEPLOY" "$DEPLOY_ROOT" "$FE_DEPLOY")
    if "${SUDO[@]}" test -d "/var/data/www"; then
        dirs+=("/var/data/www")
    fi

    local dir f
    local -a matches=()
    for dir in "${dirs[@]}"; do
        "${SUDO[@]}" test -d "$dir" || continue
        local max_depth=1
        if [[ "$dir" == "/var/data/www" ]]; then
            max_depth=3
        fi
        mapfile -t matches < <("${SUDO[@]}" find "$dir" -maxdepth "$max_depth" -type f \( -name ".env" -o -name ".env.*" \) 2>/dev/null || true)
        for f in "${matches[@]}"; do
            "${SUDO[@]}" rm -f -- "$f"
            removed=1
        done
    done

    if (( removed == 1 )); then
        ok "File .env / .env.* di direktori deploy dihapus (app ambil env dari ~/.sewerp.env)"
    else
        info "Tidak ada .env / .env.* di direktori deploy"
    fi
}

# ---------- export env ke shell (~/.sewerp.env + ~/.bashrc) ----------
install_shell_env() {
    section "Export Env ke Shell"

    local src="$TMP_DIR/backend.env"
    local target="$HOME/.sewerp.env"
    local out="$TMP_DIR/shell.env"
    [[ -f "$src" ]] || die "Env backend belum dirender"

    python3 - "$src" "$out" <<'PY'
import re
import shlex
import sys

src_path, out_path = sys.argv[1:3]
line_re = re.compile(r'^([A-Za-z_][A-Za-z0-9_]*)=(.*)$')

lines = [
    '# SewERP environment (dibuat otomatis oleh build.sh). Jangan di-commit.',
    '# Di-source otomatis dari ~/.bashrc.',
]
with open(src_path, encoding='utf-8') as fh:
    for raw in fh:
        line = raw.rstrip('\r\n')
        if not line or line.lstrip().startswith('#'):
            continue
        m = line_re.match(line)
        if not m:
            continue
        key, value = m.group(1), m.group(2)
        lines.append('export %s=%s' % (key, shlex.quote(value)))

with open(out_path, 'w', encoding='utf-8') as fh:
    fh.write('\n'.join(lines) + '\n')
PY

    if [[ -f "$target" ]] && cmp -s "$out" "$target"; then
        info "~/.sewerp.env tidak berubah"
    else
        if [[ -f "$target" ]]; then
            local ts backup
            ts="$(date +%Y%m%d-%H%M%S)"
            backup="${target}.bak.${ts}"
            cp -a "$target" "$backup"
            chmod 600 "$backup"
            prune_backups "${target}.bak."
            info "Backup ~/.sewerp.env lama -> $backup"
        fi
        install -m 0600 "$out" "$target"
        SHELL_ENV_CHANGED=1
        ok "Env shell dipasang di $target (mode 600)"
        info "Catatan: terminal yang sudah terbuka perlu 'source ~/.sewerp.env'; untuk non-interaktif gunakan 'set -a; . ~/.sewerp.env; set +a'"
    fi

    local bashrc="$HOME/.bashrc"
    if [[ $NO_SHELL_ENV -eq 1 ]]; then
        info "Lewati penambahan blok ~/.bashrc (--no-shell-env)"
    elif ! grep -qF '# >>> sewerp env >>>' "$bashrc" 2>/dev/null; then
        if [[ -f "$bashrc" ]]; then
            local ts backup
            ts="$(date +%Y%m%d-%H%M%S)"
            backup="${bashrc}.bak.${ts}"
            cp -a "$bashrc" "$backup"
            info "Backup ~/.bashrc -> $backup"
        fi
        {
            echo
            echo '# >>> sewerp env >>>'
            echo 'if [ -f "$HOME/.sewerp.env" ]; then'
            echo '    set -a'
            echo '    . "$HOME/.sewerp.env"'
            echo '    set +a'
            echo 'fi'
            echo '# <<< sewerp env <<<'
        } >> "$bashrc"
        ok "Blok source ditambahkan ke ~/.bashrc (sekali)"
    else
        info "Blok sewerp sudah ada di ~/.bashrc"
    fi
}

# ---------- render .env.production frontend ----------
render_frontend_env() {
    local out="$TMP_DIR/frontend.env.production"
    local msg
    msg="$(python3 - "$FE_SRC/.env.example" "$FE_ENV_BUILD" "$out" <<'PY'
import base64
import os
import re
import secrets
import sys

example_path, existing_path, out_path = sys.argv[1:4]
LINE_RE = re.compile(r'^([A-Za-z_][A-Za-z0-9_]*)=(.*)$')
COMMENT_RE = re.compile(r'^#\s*([A-Za-z_][A-Za-z0-9_]*)=(.*)$')
SECRET_KEY = 'VITE_SENSITIVE_DATA_SECRET'


def read_map(path):
    data = {}
    if not os.path.exists(path):
        return data
    with open(path, encoding='utf-8') as fh:
        for raw in fh:
            line = raw.rstrip('\r\n')
            if line.lstrip().startswith('#'):
                continue
            m = LINE_RE.match(line)
            if m:
                data[m.group(1)] = m.group(2)
    return data


with open(example_path, encoding='utf-8') as fh:
    example_lines = fh.read().splitlines()

example = read_map(example_path)
existing = read_map(existing_path)

generated = False
secret_value = existing.get(SECRET_KEY, '').strip()
if len(secret_value) < 16:
    secret_value = base64.b64encode(secrets.token_bytes(32)).decode('ascii')
    generated = True


def value_for(key, default):
    if key in existing and existing[key].strip() != '':
        return existing[key]
    return default


values = {}
for raw in example_lines:
    line = raw.strip()
    if line.startswith('#'):
        continue
    m = LINE_RE.match(line)
    if m:
        values[m.group(1)] = value_for(m.group(1), m.group(2))
values[SECRET_KEY] = secret_value

out_lines = []
known = set()
for raw in example_lines:
    line = raw.strip()
    m = LINE_RE.match(line) if not line.startswith('#') else None
    cm = COMMENT_RE.match(line) if line.startswith('#') else None
    if m:
        key = m.group(1)
        known.add(key)
        out_lines.append('%s=%s' % (key, values[key]))
    elif cm:
        key = cm.group(1)
        known.add(key)
        if key in existing and existing[key].strip() != '':
            out_lines.append('%s=%s' % (key, existing[key]))
        elif key == SECRET_KEY:
            out_lines.append('%s=%s' % (key, secret_value))
        else:
            out_lines.append(raw)
    else:
        out_lines.append(raw)

if SECRET_KEY not in known:
    out_lines.append('%s=%s' % (SECRET_KEY, secret_value))

for key, value in existing.items():
    if key not in known and value.strip() != '':
        out_lines.append('%s=%s' % (key, value))

with open(out_path, 'w', encoding='utf-8') as fh:
    fh.write('\n'.join(out_lines).rstrip('\n') + '\n')

if generated:
    print('Key internal di-random: ' + SECRET_KEY)
PY
)"
    if [[ -n "$msg" ]]; then
        info "$msg"
    fi

    if [[ -f "$FE_ENV_BUILD" ]] && cmp -s "$out" "$FE_ENV_BUILD"; then
        info "frontend/.env.production tidak berubah"
        return 0
    fi
    if [[ -f "$FE_ENV_BUILD" ]]; then
        local ts backup
        ts="$(date +%Y%m%d-%H%M%S)"
        backup="${FE_ENV_BUILD}.bak.${ts}"
        cp -a "$FE_ENV_BUILD" "$backup"
        chmod 600 "$backup"
        prune_backups "${FE_ENV_BUILD}.bak."
        info "Backup .env.production lama -> $backup"
    fi
    install -m 0600 "$out" "$FE_ENV_BUILD"
    ok "frontend/.env.production siap"
}

# ---------- warning config produksi ----------
env_get() {
    local file="$1" key="$2"
    [[ -f "$file" ]] || return 0
    grep -E "^${key}=" "$file" 2>/dev/null | tail -n 1 | cut -d= -f2-
}

warn_prod_config() {
    if [[ $DO_BACKEND -eq 1 && -f "$TMP_DIR/backend.env" ]]; then
        local v
        v="$(env_get "$TMP_DIR/backend.env" APP_ENV)"
        if [[ "$v" != "production" ]]; then
            warn "APP_ENV=$v (disarankan production)"
        fi
        v="$(env_get "$TMP_DIR/backend.env" CORS_ALLOW_ORIGINS)"
        if [[ "$v" == *localhost* || "$v" == *127.0.0.1* ]]; then
            warn "CORS_ALLOW_ORIGINS masih localhost: $v"
        fi
        v="$(env_get "$TMP_DIR/backend.env" IAM_FRONTEND_URL)"
        if [[ "$v" == *localhost* || "$v" == *127.0.0.1* ]]; then
            warn "IAM_FRONTEND_URL masih localhost: $v"
        fi
        v="$(env_get "$TMP_DIR/backend.env" IAM_REFRESH_COOKIE_SECURE)"
        if [[ "$v" != "true" ]]; then
            warn "IAM_REFRESH_COOKIE_SECURE=$v (disarankan true di production/HTTPS)"
        fi
        local byrKey byrSecret byrWebhook
        byrKey="$(env_get "$TMP_DIR/backend.env" BELIBAYAR_API_KEY)"
        byrSecret="$(env_get "$TMP_DIR/backend.env" BELIBAYAR_SECRET_KEY)"
        byrWebhook="$(env_get "$TMP_DIR/backend.env" BELIBAYAR_WEBHOOK_SECRET)"
        if [[ -z "$byrKey" || -z "$byrSecret" ]]; then
            warn "Belibayar belum dikonfigurasi (BELIBAYAR_API_KEY / BELIBAYAR_SECRET_KEY kosong)"
        elif [[ "$byrKey" == byr_test_* ]]; then
            warn "Belibayar masih memakai key sandbox (byr_test_…)"
        fi
        if [[ -z "$byrWebhook" ]]; then
            warn "BELIBAYAR_WEBHOOK_SECRET kosong — webhook Belibayar akan ditolak"
        fi
        v="$(env_get "$TMP_DIR/backend.env" GOOGLE_CLIENT_SECRET)"
        if [[ -z "$v" ]]; then
            warn "GOOGLE_CLIENT_SECRET kosong — Google SSO tidak akan berfungsi"
        fi
    fi
    if [[ $DO_FRONTEND -eq 1 && -f "$FE_ENV_BUILD" ]]; then
        local feSecret
        feSecret="$(env_get "$FE_ENV_BUILD" VITE_SENSITIVE_DATA_SECRET)"
        if [[ -z "$feSecret" ]]; then
            warn "VITE_SENSITIVE_DATA_SECRET kosong — enkripsi data sensitif browser memakai session key"
        fi
    fi
    echo "  (peringatan config tidak memblokir deploy; perbaiki di backend/.env atau frontend/.env.production)"
}

# ---------- build backend ----------
build_backend() {
    section "Build Backend (Go)"
    (
        cd "$BE_SRC"
        if [[ $SKIP_INSTALL -eq 0 ]]; then
            info "go mod download"
            go mod download
        fi
        if [[ $RUN_CHECKS -eq 1 ]]; then
            info "go vet ./..."
            go vet ./...
        fi
        info "go build ./cmd/api"
        CGO_ENABLED=0 GOFLAGS=-mod=readonly go build -trimpath -ldflags "-s -w" -o "$TMP_DIR/$BE_BIN" ./cmd/api
        info "go build ./cmd/migrate"
        CGO_ENABLED=0 GOFLAGS=-mod=readonly go build -trimpath -ldflags "-s -w" -o "$TMP_DIR/$MIGRATE_BIN" ./cmd/migrate
    )
    ok "Binary backend siap"
}

# ---------- build frontend ----------
build_frontend() {
    section "Build Frontend (Bun + Vite)"
    (
        cd "$FE_SRC"
        if [[ $SKIP_INSTALL -eq 0 ]]; then
            info "bun install --frozen-lockfile"
            bun install --frozen-lockfile
        fi
        if [[ $RUN_CHECKS -eq 1 ]]; then
            info "bun run typecheck"
            bun run typecheck
        fi
        info "bun run build"
        bun run build
    )
    [[ -f "$FE_SRC/dist/index.html" ]] || die "Build frontend tidak menghasilkan dist/index.html"
    ok "Build frontend selesai"
}

# ---------- deploy backend ----------
deploy_backend() {
    section "Deploy Backend -> $BE_DEPLOY"
    refresh_sudo

    if "${SUDO[@]}" test -f "$BE_DEPLOY/$BE_BIN"; then
        "${SUDO[@]}" cp -a "$BE_DEPLOY/$BE_BIN" "$BE_DEPLOY/$BE_BIN.prev"
    fi
    "${SUDO[@]}" install -m 0755 -o root -g root "$TMP_DIR/$BE_BIN" "$BE_DEPLOY/$BE_BIN.new"
    "${SUDO[@]}" mv -f "$BE_DEPLOY/$BE_BIN.new" "$BE_DEPLOY/$BE_BIN"

    "${SUDO[@]}" install -m 0755 -o root -g root "$TMP_DIR/$MIGRATE_BIN" "$BE_DEPLOY/$MIGRATE_BIN.new"
    "${SUDO[@]}" mv -f "$BE_DEPLOY/$MIGRATE_BIN.new" "$BE_DEPLOY/$MIGRATE_BIN"

    "${SUDO[@]}" mkdir -p "$BE_DEPLOY/storage_data"
    if [[ -d "$BE_SRC/storage_data" ]]; then
        info "Sinkronisasi storage_data (tanpa hapus file lama)"
        "${SUDO[@]}" rsync -a --chown="$(id -un):$(id -gn)" "$BE_SRC/storage_data/" "$BE_DEPLOY/storage_data/"
    fi
    "${SUDO[@]}" chown -R "$(id -un):$(id -gn)" "$BE_DEPLOY/storage_data"

    if [[ $RUN_MIGRATE -eq 1 ]]; then
        info "Menjalankan migrasi database (migrate up)"
        load_shell_env
        ( cd "$BE_DEPLOY" && "./$MIGRATE_BIN" up )
    fi
    ok "Backend terpasang (binary + storage_data)"
}

# ---------- deploy frontend ----------
deploy_frontend() {
    section "Deploy Frontend -> $FE_DIST"
    refresh_sudo

    local new="$FE_DEPLOY/dist.new"
    local prev="$FE_DEPLOY/dist.prev"
    local cur="$FE_DIST"

    "${SUDO[@]}" rm -rf "$new"
    "${SUDO[@]}" mkdir -p "$new"
    "${SUDO[@]}" rsync -a --delete --chown=www-data:www-data "$FE_SRC/dist/" "$new/"
    "${SUDO[@]}" find "$new" -type d -exec chmod 755 {} +
    "${SUDO[@]}" find "$new" -type f -exec chmod 644 {} +

    "${SUDO[@]}" rm -rf "$prev"
    if "${SUDO[@]}" test -d "$cur"; then
        "${SUDO[@]}" mv "$cur" "$prev"
    fi
    if ! "${SUDO[@]}" mv "$new" "$cur"; then
        if "${SUDO[@]}" test -d "$prev"; then
            "${SUDO[@]}" mv "$prev" "$cur" || true
        fi
        die "Gagal swap direktori dist frontend"
    fi
    ok "Frontend terpasang di $cur"
}

# ---------- PM2 ----------
pm2_available() { command -v pm2 >/dev/null 2>&1; }

pm2_field() {
    local name="$1" field="$2"
    pm2 jlist 2>/dev/null | python3 -c '
import json, sys
name, field = sys.argv[1], sys.argv[2]
try:
    data = json.load(sys.stdin)
except Exception:
    sys.exit(0)
for proc in data:
    if proc.get("name") == name:
        env = proc.get("pm2_env", {})
        val = env.get(field)
        if val is None:
            val = proc.get(field, "")
        if isinstance(val, list):
            val = " ".join(str(x) for x in val)
        print(val if val is not None else "")
        break
' "$name" "$field"
}

pm2_config_matches() {
    local name="$1"
    if ! pm2 describe "$name" >/dev/null 2>&1; then
        return 0  # belum ada; biarkan startOrReload yang membuat
    fi
    local script cwd
    script="$(pm2_field "$name" pm_exec_path)"
    cwd="$(pm2_field "$name" pm_cwd)"
    [[ "$script" == "$BE_DEPLOY/$BE_BIN" && "$cwd" == "$BE_DEPLOY" ]]
}

pm2_startup_once() {
    if ! command -v systemctl >/dev/null 2>&1; then
        warn "systemctl tidak tersedia; pm2 startup dilewati"
        return 0
    fi
    if systemctl list-unit-files 'pm2-*.service' --no-legend --no-pager 2>/dev/null | grep -q '^pm2-'; then
        info "PM2 startup sudah terpasang; lewati"
        return 0
    fi
    refresh_sudo
    local pm2_bin
    pm2_bin="$(command -v pm2)"
    info "Memasang PM2 startup sekali untuk user $(id -un)"
    if sudo env PATH="$PATH" "$pm2_bin" startup systemd -u "$(id -un)" --hp "$HOME"; then
        ok "PM2 startup terpasang (auto-start saat boot)"
    else
        warn "pm2 startup gagal; backend tidak auto-start saat reboot"
    fi
}

pm2_step() {
    section "Update PM2"
    if ! pm2_available; then
        warn "pm2 tidak ditemukan; lewati update PM2"
        return 0
    fi

    # Frontend kini static via nginx. Untuk --frontend-only, cukup bersihkan
    # proses PM2 frontend lama tanpa menyentuh backend/daemon PM2.
    if [[ $DO_BACKEND -eq 0 ]]; then
        if pm2 describe "$FE_APP_NAME" >/dev/null 2>&1; then
            info "Menghapus proses PM2 frontend lama ($FE_APP_NAME)"
            pm2 delete "$FE_APP_NAME" >/dev/null 2>&1 || true
            pm2 save >/dev/null
            ok "Proses PM2 frontend lama dihapus"
        else
            info "Tidak ada proses PM2 frontend; tidak ada yang diubah"
        fi
        return 0
    fi

    load_shell_env

    local pm2_upd_err
    if ! pm2_upd_err="$(pm2 update 2>&1)"; then
        warn "pm2 update mengembalikan error (lanjut): $pm2_upd_err"
    fi

    if [[ $DO_BACKEND -eq 1 ]]; then
        if pm2 describe "$BE_APP_NAME" >/dev/null 2>&1 && { [[ $SHELL_ENV_CHANGED -eq 1 ]] || ! pm2_config_matches "$BE_APP_NAME"; }; then
            info "Env/konfigurasi proses $BE_APP_NAME berubah; recreate agar tidak ada key lama tersisa"
            pm2 delete "$BE_APP_NAME" >/dev/null 2>&1 || true
        fi
        pm2 startOrReload "$ECOSYSTEM" --only "$BE_APP_NAME" --update-env
        ok "Proses $BE_APP_NAME diperbarui"
    fi

    if [[ $DO_FRONTEND -eq 1 ]] && pm2 describe "$FE_APP_NAME" >/dev/null 2>&1; then
        info "Menghapus proses PM2 frontend lama ($FE_APP_NAME)"
        pm2 delete "$FE_APP_NAME" >/dev/null 2>&1 || true
    fi

    pm2 save >/dev/null

    pm2_startup_once
    ok "PM2 diperbarui dan disimpan"
}

# ---------- verifikasi & rollback ----------
wait_url() {
    local url="$1" host="${2:-}" tries="${3:-15}" i
    for (( i = 1; i <= tries; i++ )); do
        if [[ -n "$host" ]]; then
            curl -fsS --max-time 2 -H "Host: $host" -o /dev/null "$url" 2>/dev/null && return 0
        else
            curl -fsS --max-time 2 -o /dev/null "$url" 2>/dev/null && return 0
        fi
        sleep 1
    done
    return 1
}

rollback_backend() {
    if "${SUDO[@]}" test -f "$BE_DEPLOY/$BE_BIN.prev"; then
        warn "Rollback backend ke binary sebelumnya"
        "${SUDO[@]}" cp -a "$BE_DEPLOY/$BE_BIN.prev" "$BE_DEPLOY/$BE_BIN.rollback" || true
        "${SUDO[@]}" mv -f "$BE_DEPLOY/$BE_BIN.rollback" "$BE_DEPLOY/$BE_BIN" || true
        if pm2_available && [[ $NO_PM2 -eq 0 ]]; then
            pm2 restart "$BE_APP_NAME" --update-env >/dev/null 2>&1 || true
        fi
    else
        warn "Tidak ada binary .prev untuk rollback backend"
    fi
}

rollback_frontend() {
    if "${SUDO[@]}" test -d "$FE_DEPLOY/dist.prev"; then
        warn "Rollback frontend ke dist sebelumnya"
        "${SUDO[@]}" rm -rf "$FE_DEPLOY/dist.rollback"
        if "${SUDO[@]}" test -d "$FE_DIST"; then
            "${SUDO[@]}" mv "$FE_DIST" "$FE_DEPLOY/dist.rollback" || true
        fi
        "${SUDO[@]}" mv "$FE_DEPLOY/dist.prev" "$FE_DIST" || true
        "${SUDO[@]}" rm -rf "$FE_DEPLOY/dist.rollback"
    else
        warn "Tidak ada dist.prev untuk rollback frontend"
    fi
}

verify_deploy() {
    section "Verifikasi"
    if [[ $DO_BACKEND -eq 1 ]]; then
        if ! wait_url "http://127.0.0.1:8080/healthz" "" 20; then
            rollback_backend
            die "Health check backend gagal (http://127.0.0.1:8080/healthz)"
        fi
        ok "Backend sehat (/healthz)"
    fi

    if [[ $DO_FRONTEND -eq 1 ]]; then
        if [[ $NGINX_ACTIVE -eq 1 ]]; then
            if ! wait_url "http://127.0.0.1/" "qa-sewerp.hikuga.my.id" 10; then
                rollback_frontend
                die "Frontend via nginx gagal diakses (http://127.0.0.1/)"
            fi
            ok "Frontend via nginx OK"
        else
            warn "nginx tidak aktif; verifikasi nginx dilewati"
        fi

        "${SUDO[@]}" rm -rf "$FE_DEPLOY/dist.prev"
    fi
}

# ---------- aktivasi akun ----------
read_env_value() {
    local file="$1" key="$2" line k v
    [[ -f "$file" ]] || return 1
    while IFS= read -r line || [[ -n "$line" ]]; do
        line="${line%$'\r'}"
        [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
        [[ "$line" == *=* ]] || continue
        k="${line%%=*}"
        k="${k//[[:space:]]/}"
        [[ "$k" == "$key" ]] || continue
        v="${line#*=}"
        if [[ ${#v} -ge 2 ]]; then
            if [[ "${v:0:1}" == '"' && "${v: -1}" == '"' ]] || [[ "${v:0:1}" == "'" && "${v: -1}" == "'" ]]; then
                v="${v:1:${#v}-2}"
            fi
        fi
        printf '%s' "$v"
        return 0
    done < "$file"
    return 1
}

load_activate_env() {
    # Utamakan env persisten yang dipakai PM2 (hasil build.sh).
    if [[ -f "$HOME/.sewerp.env" ]]; then
        set -a
        # shellcheck disable=SC1090
        . "$HOME/.sewerp.env"
        set +a
    fi
    # Fallback ke backend/.env untuk key yang belum ada.
    if [[ -z "${DATABASE_URL:-}" ]]; then
        DATABASE_URL="$(read_env_value "$BE_SRC/.env" DATABASE_URL || true)"
        export DATABASE_URL
    fi
    if [[ -z "${APP_BLIND_INDEX_SECRET:-}" ]]; then
        APP_BLIND_INDEX_SECRET="$(read_env_value "$BE_SRC/.env" APP_BLIND_INDEX_SECRET || true)"
        export APP_BLIND_INDEX_SECRET
    fi
    [[ -n "${DATABASE_URL:-}" ]] || die "DATABASE_URL tidak ditemukan di ~/.sewerp.env / backend/.env"
    [[ -n "${APP_BLIND_INDEX_SECRET:-}" ]] || die "APP_BLIND_INDEX_SECRET tidak ditemukan di ~/.sewerp.env / backend/.env"
}

activate_account() {
    section "Aktivasi Akun"

    local role email
    role="$(printf '%s' "$ACTIVATE_ROLE" | tr '[:upper:]' '[:lower:]')"
    email="$(printf '%s' "$ACTIVATE_EMAIL" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' | tr '[:upper:]' '[:lower:]')"

    [[ "$email" =~ ^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$ ]] || die "Format email tidak valid: $ACTIVATE_EMAIL"
    [[ "$role" =~ ^[a-z0-9_-]+$ ]] || die "Slug role tidak valid: $ACTIVATE_ROLE"

    command -v psql >/dev/null 2>&1 || die "Perintah 'psql' tidak ditemukan"
    command -v python3 >/dev/null 2>&1 || die "Perintah 'python3' tidak ditemukan"

    load_activate_env

    local example_secret
    example_secret="$(read_env_value "$BE_SRC/.env.example" APP_BLIND_INDEX_SECRET || true)"
    [[ "$APP_BLIND_INDEX_SECRET" != "$example_secret" ]] || die "APP_BLIND_INDEX_SECRET masih placeholder; jalankan ./build.sh --env-only dulu"

    local idx
    if ! idx="$(python3 - "$APP_BLIND_INDEX_SECRET" "$email" <<'PY'
import base64
import hashlib
import hmac
import sys

try:
    secret = base64.b64decode(sys.argv[1].strip(), validate=True)
except Exception:
    raise SystemExit("APP_BLIND_INDEX_SECRET bukan base64 valid")
if len(secret) < 32:
    raise SystemExit("APP_BLIND_INDEX_SECRET minimal 32 byte")
digest = hmac.new(secret, sys.argv[2].encode('utf-8'), hashlib.sha256).digest()
print(base64.b64encode(digest).decode('ascii'))
PY
)"; then
        die "Gagal menghitung blind index email"
    fi

    local uid rid
    if ! uid="$(psql "$DATABASE_URL" -X -qAt -v ON_ERROR_STOP=1 -v idx="$idx" <<'SQL'
SELECT id FROM iam.users WHERE email_blind_index = :'idx' AND deleted_at IS NULL LIMIT 1;
SQL
)"; then
        die "Query user gagal"
    fi
    [[ -n "$uid" ]] || die "Akun Google dengan email $email tidak ditemukan (pastikan email sama dengan login Google dan env APP_BLIND_INDEX_SECRET sama dengan aplikasi)"

    if ! rid="$(psql "$DATABASE_URL" -X -qAt -v ON_ERROR_STOP=1 -v slug="$role" <<'SQL'
SELECT id FROM iam.roles WHERE slug = :'slug' LIMIT 1;
SQL
)"; then
        die "Query role gagal"
    fi
    [[ -n "$rid" ]] || die "Role '$role' tidak ditemukan di iam.roles (contoh: owner, admin, production_staff, qc_staff)"

    psql "$DATABASE_URL" -X -q -v ON_ERROR_STOP=1 -v uid="$uid" -v rid="$rid" <<'SQL' || die "Aktivasi akun gagal"
BEGIN;
UPDATE iam.users
SET status = 'active',
    approved_at = COALESCE(approved_at, now()),
    rejection_reason = NULL,
    updated_at = now()
WHERE id = :'uid';

INSERT INTO iam.user_roles (user_id, role_id)
VALUES (:'uid', :'rid')
ON CONFLICT (user_id, role_id) DO NOTHING;
COMMIT;
SQL

    ok "Akun $email aktif (user_id=$uid)"
    ok "Role '$role' terpasang"
    psql "$DATABASE_URL" -X -q -v ON_ERROR_STOP=1 -v uid="$uid" <<'SQL'
SELECT u.id, u.status, COALESCE(string_agg(r.slug, ', ' ORDER BY r.slug), '-') AS roles
FROM iam.users u
LEFT JOIN iam.user_roles ur ON ur.user_id = u.id
LEFT JOIN iam.roles r ON r.id = ur.role_id
WHERE u.id = :'uid'
GROUP BY u.id, u.status;
SQL
    info "Tidak perlu restart backend; user cukup refresh/login ulang"
}

# ---------- main ----------
main() {
    if [[ $ACTIVATE -eq 1 ]]; then
        activate_account
        exit 0
    fi

    preflight

    if [[ $DO_BACKEND -eq 1 ]]; then
        section "Siapkan Env Backend"
        render_backend_env
    fi
    if [[ $DO_FRONTEND -eq 1 ]]; then
        section "Siapkan Env Frontend"
        render_frontend_env
    fi

    if [[ $DO_BACKEND -eq 1 || $DO_FRONTEND -eq 1 ]]; then
        warn_prod_config
    fi

    if [[ $ENV_ONLY -eq 1 ]]; then
        if [[ $DO_BACKEND -eq 1 ]]; then
            install_shell_env
            remove_backend_env
        fi
        ok "Selesai (--env-only)"
        exit 0
    fi

    # Build dulu semua artefak, baru deploy, supaya kegagalan build tidak
    # meninggalkan deploy setengah jadi.
    if [[ $DO_BACKEND -eq 1 ]]; then
        build_backend
    fi
    if [[ $DO_FRONTEND -eq 1 ]]; then
        build_frontend
    fi

    if [[ $DO_BACKEND -eq 1 ]]; then
        install_shell_env
        remove_backend_env
        deploy_backend
    fi
    if [[ $DO_FRONTEND -eq 1 ]]; then
        deploy_frontend
    fi

    if [[ $NO_PM2 -eq 0 ]]; then
        pm2_step
    else
        warn "--no-pm2 aktif; proses PM2 tidak diubah"
    fi

    verify_deploy

    section "Selesai"
    ok "Deploy produksi berhasil"
    if [[ $NO_PM2 -eq 0 ]] && pm2_available; then
        echo
        pm2 status
    fi
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
    main "$@"
fi
