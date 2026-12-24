#!/usr/bin/env bash
#
# deploy-remote.sh — remote atomic deploy SewERP ke Raspberry Pi (linux/arm64)
#
#   - Tanpa sudo untuk seluruh operasi file di /var/www/sewerp
#     (syarat sekali di awal: sudo chown -R <deploy-user>:www-data /var/www/sewerp)
#   - Hanya memakai `sudo -n systemctl ...` untuk restart/status service systemd
#   - Membuat backup timestamped + SHA per binary (sewerp-app & sewerp-migrate)
#     di /var/www/sewerp/backend/backups/ dengan retensi otomatis (default 5 terbaru)
#   - Env ~/.sewerp.env disinkronkan oleh workflow CI dari SEWERP_ENV_FILE;
#     script ini memverifikasi checksum-nya, mewajibkan restart bila env berubah,
#     dan tidak menyentuh backend/storage_data.
#
set -Eeuo pipefail

WORK_DIR="${WORK_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)}"
TARGET="${TARGET:-all}"
RUN_MIGRATE="${RUN_MIGRATE:-1}"
SHORT_SHA="${SHORT_SHA:-unknown}"
EXPECTED_ARCH="${EXPECTED_ARCH:-aarch64}"
DEPLOY_ROOT="${DEPLOY_ROOT:-/var/www/sewerp}"
SERVICE_NAME="${SERVICE_NAME:-sewerp-backend}"
HEALTHZ_URL="${HEALTHZ_URL:-http://127.0.0.1:8080/healthz}"
NGINX_HOST="${NGINX_HOST:-qa-sewerp.hikuga.my.id}"
BACKUP_KEEP="${BACKUP_KEEP:-5}"
EXPECTED_ENV_SHA256="${EXPECTED_ENV_SHA256:-}"
ENV_CHANGED="${ENV_CHANGED:-0}"

BE_DEPLOY="${DEPLOY_ROOT}/backend"
BE_BACKUPS="${BE_DEPLOY}/backups"
FE_DEPLOY="${DEPLOY_ROOT}/frontend"
FE_DIST="${FE_DEPLOY}/dist"
BE_BIN="sewerp-app"
MIGRATE_BIN="sewerp-migrate"
ENV_FILE="${HOME}/.sewerp.env"
EXTRACT_DIR=""

DO_BACKEND=0
DO_FRONTEND=0
case "$TARGET" in
    all)      DO_BACKEND=1; DO_FRONTEND=1 ;;
    backend)  DO_BACKEND=1 ;;
    frontend) DO_FRONTEND=1 ;;
    *)        echo "✗ TARGET tidak valid: $TARGET (pakai all|backend|frontend)" >&2; exit 1 ;;
esac

info()    { echo "ℹ $*"; }
ok()      { echo "✓ $*"; }
warn()    { echo "⚠ $*" >&2; }
section() { echo; echo "== $* =="; }
die()     { echo "✗ $*" >&2; exit 1; }

cleanup() {
    if [[ -n "${WORK_DIR:-}" && "$WORK_DIR" == /tmp/sewerp-deploy-* && -d "$WORK_DIR" ]]; then
        rm -rf -- "$WORK_DIR"
    fi
}
trap cleanup EXIT
trap 'rc=$?; echo; echo "✗ Deploy remote gagal (baris $LINENO, exit $rc)" >&2' ERR

prune_backups() {
    local prefix="$1"
    local keep="$2"
    local -a files=()
    mapfile -t files < <(ls -1t "${prefix}"* 2>/dev/null || true)
    local i
    for (( i = keep; i < ${#files[@]}; i++ )); do
        rm -f -- "${files[$i]}"
        info "Prune backup lama: ${files[$i]}"
    done
}

backup_binary() {
    local bin_name="$1"
    local src="${BE_DEPLOY}/${bin_name}"
    if [[ ! -f "$src" ]]; then
        info "Belum ada binary lama untuk di-backup: ${src}"
        return 0
    fi
    local ts backup_path
    ts="$(date +%Y%m%d-%H%M%S)"
    backup_path="${BE_BACKUPS}/${bin_name}.bak.${ts}.${SHORT_SHA}"
    cp -a -- "$src" "$backup_path"
    chmod 0750 "$backup_path"
    cp -a -- "$src" "${src}.prev"
    ok "Backup ${bin_name} -> ${backup_path}"
    prune_backups "${BE_BACKUPS}/${bin_name}.bak." "$BACKUP_KEEP"
}

remove_stray_env_files() {
    local removed=0 dir f
    local -a matches=()
    for dir in "$BE_DEPLOY" "$DEPLOY_ROOT" "$FE_DEPLOY"; do
        [[ -d "$dir" ]] || continue
        mapfile -t matches < <(find "$dir" -maxdepth 1 -type f \( -name ".env" -o -name ".env.*" \) 2>/dev/null || true)
        for f in "${matches[@]}"; do
            rm -f -- "$f"
            removed=1
        done
    done
    if (( removed == 1 )); then
        ok "File .env / .env.* tersesat di direktori deploy dihapus (sumber env: ~/.sewerp.env)"
    fi
}

validate_shell_env() {
    [[ -f "$ENV_FILE" ]] || die "${ENV_FILE} tidak ditemukan. Siapkan ~/.sewerp.env (mode 600) di server terlebih dahulu."
    [[ "$ENV_CHANGED" == "0" || "$ENV_CHANGED" == "1" ]] || die "ENV_CHANGED tidak valid: ${ENV_CHANGED}"
    [[ -n "$EXPECTED_ENV_SHA256" ]] || die "EXPECTED_ENV_SHA256 wajib diisi oleh workflow deploy"
    [[ "$EXPECTED_ENV_SHA256" =~ ^[0-9a-f]{64}$ ]] || die "EXPECTED_ENV_SHA256 bukan SHA-256 valid"

    local perms actual_sha
    perms="$(stat -c '%a' "$ENV_FILE" 2>/dev/null || echo "")"
    if [[ "$perms" != "600" ]]; then
        die "Permission ${ENV_FILE} adalah ${perms}; wajib 600"
    fi
    actual_sha="$(sha256sum "$ENV_FILE" | awk '{print $1}')"
    if [[ "$actual_sha" != "$EXPECTED_ENV_SHA256" ]]; then
        die "Checksum ${ENV_FILE} (${actual_sha}) tidak sama dengan SEWERP_ENV_FILE terbaru (${EXPECTED_ENV_SHA256}); sinkronisasi env gagal"
    fi
    ok "Checksum env server sesuai SEWERP_ENV_FILE terbaru"

    set -a
    # shellcheck disable=SC1090
    . "$ENV_FILE"
    set +a

    [[ -n "${DATABASE_URL:-}" ]] || die "DATABASE_URL kosong di ${ENV_FILE}"
    [[ -n "${APP_ACTIVE_KEK_VERSION:-}" ]] || die "APP_ACTIVE_KEK_VERSION kosong di ${ENV_FILE}"
    [[ -n "${APP_BLIND_INDEX_SECRET:-}" ]] || die "APP_BLIND_INDEX_SECRET kosong di ${ENV_FILE}"
    if [[ "${APP_ENV:-}" != "production" ]]; then
        warn "APP_ENV=${APP_ENV:-kosong} (disarankan production)"
    fi
    if [[ -z "${BITESHIP_API_KEY:-}" ]]; then
        warn "BITESHIP_API_KEY kosong di ${ENV_FILE} (integrasi Biteship nonaktif)"
    fi
    if [[ "$ENV_CHANGED" == "1" ]]; then
        ok "Env server berubah dari versi sebelumnya; backend wajib direstart"
    else
        info "Env server tidak berubah dari versi sebelumnya"
    fi
}

preflight() {
    section "Preflight (Raspberry Pi)"

    local arch
    arch="$(uname -m)"
    [[ "$arch" == "$EXPECTED_ARCH" ]] || die "Arsitektur server adalah '${arch}', bukan '${EXPECTED_ARCH}'"
    ok "Arsitektur sesuai: ${arch}"

    for cmd in tar sha256sum curl install find; do
        command -v "$cmd" >/dev/null 2>&1 || die "Perintah '${cmd}' tidak ditemukan"
    done

    [[ -f "${WORK_DIR}/sewerp-release.tar.gz" ]] || die "sewerp-release.tar.gz tidak ditemukan di ${WORK_DIR}"
    [[ -f "${WORK_DIR}/SHA256SUMS" ]] || die "SHA256SUMS tidak ditemukan di ${WORK_DIR}"

    (cd "$WORK_DIR" && sha256sum -c SHA256SUMS)
    ok "Checksum release valid"

    [[ -d "$DEPLOY_ROOT" ]] || die "${DEPLOY_ROOT} belum ada; lakukan setup kepemilikan folder sekali di awal"
    validate_shell_env
    if [[ $DO_BACKEND -eq 1 ]]; then
        mkdir -p "$BE_DEPLOY" "$BE_BACKUPS" "${BE_DEPLOY}/storage_data"
        [[ -w "$BE_DEPLOY" ]] || die "${BE_DEPLOY} tidak bisa ditulis tanpa sudo. Jalankan sekali: sudo chown -R $(id -un):www-data ${DEPLOY_ROOT}"
    fi
    if [[ $DO_FRONTEND -eq 1 ]]; then
        mkdir -p "$FE_DEPLOY"
        [[ -w "$FE_DEPLOY" ]] || die "${FE_DEPLOY} tidak bisa ditulis tanpa sudo. Jalankan sekali: sudo chown -R $(id -un):www-data ${DEPLOY_ROOT}"
    fi

    EXTRACT_DIR="${WORK_DIR}/extracted"
    mkdir -p "$EXTRACT_DIR"
    tar -xzf "${WORK_DIR}/sewerp-release.tar.gz" -C "$EXTRACT_DIR"
    ok "Release diekstrak"
}

deploy_backend() {
    section "Deploy Backend -> ${BE_DEPLOY}"
    local src_app="${EXTRACT_DIR}/backend/${BE_BIN}"
    local src_mig="${EXTRACT_DIR}/backend/${MIGRATE_BIN}"
    [[ -f "$src_app" ]] || die "Binary ${BE_BIN} tidak ditemukan di release"
    [[ -f "$src_mig" ]] || die "Binary ${MIGRATE_BIN} tidak ditemukan di release"

    chmod 0750 "$BE_BACKUPS"
    backup_binary "$BE_BIN"
    backup_binary "$MIGRATE_BIN"

    install -m 0755 "$src_app" "${BE_DEPLOY}/${BE_BIN}.new"
    mv -f -- "${BE_DEPLOY}/${BE_BIN}.new" "${BE_DEPLOY}/${BE_BIN}"

    install -m 0755 "$src_mig" "${BE_DEPLOY}/${MIGRATE_BIN}.new"
    mv -f -- "${BE_DEPLOY}/${MIGRATE_BIN}.new" "${BE_DEPLOY}/${MIGRATE_BIN}"

    remove_stray_env_files

    if [[ "$RUN_MIGRATE" == "1" ]]; then
        info "Menjalankan migrasi database (${MIGRATE_BIN} up)"
        (
            set -a
            # shellcheck disable=SC1090
            . "$ENV_FILE"
            set +a
            cd "$BE_DEPLOY"
            "./${MIGRATE_BIN}" up
        )
        ok "Migrasi database selesai"
    else
        info "Migrasi dilewati (RUN_MIGRATE=${RUN_MIGRATE})"
    fi

    ok "Binary backend terpasang (storage_data tidak tersentuh)"
}

deploy_frontend() {
    section "Deploy Frontend -> ${FE_DIST}"
    local src_dist="${EXTRACT_DIR}/frontend/dist"
    [[ -f "${src_dist}/index.html" ]] || die "frontend/dist/index.html tidak ditemukan di release"

    local new="${FE_DEPLOY}/dist.new"
    local prev="${FE_DEPLOY}/dist.prev"

    rm -rf -- "$new"
    mkdir -p "$new"
    cp -a "${src_dist}/." "$new/"
    find "$new" -type d -exec chmod 0755 {} +
    find "$new" -type f -exec chmod 0644 {} +

    rm -rf -- "$prev"
    if [[ -d "$FE_DIST" ]]; then
        mv -- "$FE_DIST" "$prev"
    fi
    if ! mv -- "$new" "$FE_DIST"; then
        if [[ -d "$prev" ]]; then
            mv -- "$prev" "$FE_DIST" || true
        fi
        die "Gagal swap direktori frontend dist"
    fi
    ok "Frontend terpasang di ${FE_DIST}"
}

restart_service() {
    section "Restart systemd (${SERVICE_NAME})"
    command -v systemctl >/dev/null 2>&1 || die "systemctl tidak ditemukan"
    sudo -n systemctl restart "$SERVICE_NAME" || die "Gagal menjalankan 'sudo -n systemctl restart ${SERVICE_NAME}'. Cek /etc/sudoers.d/sewerp-deploy"
    ok "Service ${SERVICE_NAME} direstart"
}

wait_url() {
    local url="$1" host="${2:-}" tries="${3:-20}" i
    for (( i = 1; i <= tries; i++ )); do
        if [[ -n "$host" ]]; then
            curl -fsS --max-time 2 -H "Host: ${host}" -o /dev/null "$url" 2>/dev/null && return 0
        else
            curl -fsS --max-time 2 -o /dev/null "$url" 2>/dev/null && return 0
        fi
        sleep 1
    done
    return 1
}

restore_env_if_changed() {
    if [[ "$ENV_CHANGED" == "1" && -f "${ENV_FILE}.prev" ]]; then
        cp -a -- "${ENV_FILE}.prev" "${ENV_FILE}.rollback"
        chmod 600 "${ENV_FILE}.rollback"
        mv -f -- "${ENV_FILE}.rollback" "$ENV_FILE"
        ok "Env server dikembalikan ke versi sebelumnya (${ENV_FILE}.prev)"
    fi
}

rollback_backend() {
    if [[ $DO_BACKEND -eq 1 ]]; then
        warn "Rollback binary backend ke versi .prev"
        if [[ -f "${BE_DEPLOY}/${BE_BIN}.prev" ]]; then
            cp -a -- "${BE_DEPLOY}/${BE_BIN}.prev" "${BE_DEPLOY}/${BE_BIN}.rollback"
            mv -f -- "${BE_DEPLOY}/${BE_BIN}.rollback" "${BE_DEPLOY}/${BE_BIN}"
        fi
        if [[ -f "${BE_DEPLOY}/${MIGRATE_BIN}.prev" ]]; then
            cp -a -- "${BE_DEPLOY}/${MIGRATE_BIN}.prev" "${BE_DEPLOY}/${MIGRATE_BIN}.rollback"
            mv -f -- "${BE_DEPLOY}/${MIGRATE_BIN}.rollback" "${BE_DEPLOY}/${MIGRATE_BIN}"
        fi
    fi
    restore_env_if_changed
    sudo -n systemctl restart "$SERVICE_NAME" >/dev/null 2>&1 || true
    if command -v journalctl >/dev/null 2>&1; then
        warn "30 baris terakhir log ${SERVICE_NAME}:"
        journalctl -u "$SERVICE_NAME" -n 30 --no-pager 2>/dev/null || true
    fi
}

verify_service_env() {
    local pid log
    pid="$(sudo -n systemctl show -p MainPID --value "$SERVICE_NAME" 2>/dev/null || systemctl show -p MainPID --value "$SERVICE_NAME" 2>/dev/null || true)"
    [[ -n "$pid" && "$pid" != "0" ]] || die "MainPID service ${SERVICE_NAME} tidak ditemukan"

    # NoNewPrivileges=true pada unit membuat /proc/<pid>/environ tidak bisa
    # dibaca walau UID sama. Verifikasi lewat log startup proses yang baru.
    command -v journalctl >/dev/null 2>&1 || die "journalctl tidak ditemukan untuk verifikasi env proses ${SERVICE_NAME}"
    log="$(journalctl -u "$SERVICE_NAME" -n 500 --no-pager 2>/dev/null | grep -F "[${pid}]" || true)"
    if ! grep -q '"message":"config loaded"' <<< "$log"; then
        die "Log proses ${SERVICE_NAME} (PID ${pid}) tidak memuat marker config loaded"
    fi
    if ! grep -q '"env_source":"process"' <<< "$log"; then
        die "Proses ${SERVICE_NAME} (PID ${pid}) tidak memakai env proses"
    fi
    if grep -qE '^(export[[:space:]]+)?BITESHIP_API_KEY=.+' "$ENV_FILE"; then
        if ! grep -q '"biteship_configured":true' <<< "$log"; then
            die "Proses ${SERVICE_NAME} (PID ${pid}) tidak memuat BITESHIP_API_KEY; service tidak memakai env terbaru"
        fi
    fi
    ok "Proses ${SERVICE_NAME} (PID ${pid}) memuat env kritis dan Biteship sesuai ${ENV_FILE}"
}

rollback_frontend() {
    if [[ -d "${FE_DEPLOY}/dist.prev" ]]; then
        warn "Rollback frontend ke dist.prev"
        rm -rf -- "${FE_DEPLOY}/dist.rollback"
        if [[ -d "$FE_DIST" ]]; then
            mv -- "$FE_DIST" "${FE_DEPLOY}/dist.rollback" || true
        fi
        mv -- "${FE_DEPLOY}/dist.prev" "$FE_DIST" || true
        rm -rf -- "${FE_DEPLOY}/dist.rollback"
    fi
}

verify_deploy() {
    section "Verifikasi"
    if [[ $DO_BACKEND -eq 1 || "$ENV_CHANGED" == "1" ]]; then
        if ! wait_url "$HEALTHZ_URL" "" 20; then
            rollback_backend
            die "Health check backend gagal (${HEALTHZ_URL})"
        fi
        sudo -n systemctl is-active "$SERVICE_NAME" >/dev/null || {
            rollback_backend
            die "Service ${SERVICE_NAME} tidak aktif"
        }
        verify_service_env
        ok "Backend sehat (${HEALTHZ_URL})"
    fi

    if [[ $DO_FRONTEND -eq 1 ]]; then
        if command -v systemctl >/dev/null 2>&1 && systemctl is-active --quiet nginx; then
            if [[ -n "$NGINX_HOST" ]]; then
                if ! wait_url "http://127.0.0.1/" "$NGINX_HOST" 10; then
                    rollback_frontend
                    die "Frontend via nginx gagal diakses (Host: ${NGINX_HOST})"
                fi
                ok "Frontend via nginx OK (Host: ${NGINX_HOST})"
            else
                info "NGINX_HOST kosong; verifikasi nginx dilewati"
            fi
        else
            warn "nginx tidak aktif; verifikasi nginx dilewati"
        fi
        rm -rf -- "${FE_DEPLOY}/dist.prev"
    fi
}

main() {
    preflight
    if [[ $DO_BACKEND -eq 1 ]]; then
        deploy_backend
    fi
    if [[ $DO_FRONTEND -eq 1 ]]; then
        deploy_frontend
    fi
    if [[ $DO_BACKEND -eq 1 || "$ENV_CHANGED" == "1" ]]; then
        restart_service
    fi
    verify_deploy

    section "Selesai"
    ok "Deploy QA (SHA=${SHORT_SHA}) berhasil"
}

main "$@"
