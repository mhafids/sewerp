#!/usr/bin/env bash
# =============================================================================
# seed-customers-api.sh
# Seed realistic demo data via the REST API (no direct DB access):
#   Phase 1: 110 customers  -> POST /api/v1/crm/customers
#   Phase 2: 105 surcharges -> POST /api/v1/crm/surcharges
#   Phase 3: 150 price lists-> POST /api/v1/crm/price-lists
# Requires: bash 5+, curl, jq. Idempotent per phase (skips phases already seeded).
# Usage: ./seed-customers-api.sh [--base-url http://localhost:8080]
# =============================================================================
set -u

BASE_URL="http://localhost:8080"
while [ $# -gt 0 ]; do
  case "$1" in
    --base-url) BASE_URL="$2"; shift 2 ;;
    *) echo "Unknown arg: $1" >&2; exit 1 ;;
  esac
done

COUNT_CUSTOMERS=110
COUNT_SURCHARGES=105
COUNT_PRICELISTS=150
SLEEP_BETWEEN=0.25   # rate limiter is 300 req/min

FAILURES=0

# ---------- helpers ----------------------------------------------------------

# Generate a valid UUIDv7 (time-based) purely in bash.
uuidv7() {
  local ts r s v
  ts=$(printf '%012x' "$(date +%s%3N)")
  r=$(od -An -N10 -tx1 /dev/urandom | tr -d ' \n')
  s="${ts}${r}"                                   # 32 hex digits
  v=$(( (0x${s:16:1} & 0x3) | 0x8 ))              # variant nibble 8/9/a/b
  s="${s:0:12}7${s:13:3}$(printf '%x' "$v")${s:17:15}"
  echo "${s:0:8}-${s:8:4}-${s:12:4}-${s:16:4}-${s:20:12}"
}

# Random integer in [1..max]
rnd() { echo $(( (RANDOM % $1) + 1 )); }

# Random element of an array: rpick arrname
rpick() {
  local -n _arr=$1
  echo "${_arr[RANDOM % ${#_arr[@]}]}"
}

api_get() {
  curl -s "$BASE_URL$1" --max-time 15
}

# POST JSON with Idempotency-Key; retries 429/5xx. Result in POST_STATUS/POST_BODY.
post_json() {
  local endpoint=$1 json=$2 attempt
  for attempt in 1 2 3 4; do
    POST_STATUS=$(curl -s -o /tmp/opencode/seed_resp.json -w '%{http_code}' \
      -X POST "$BASE_URL$endpoint" \
      -H "Content-Type: application/json" \
      -H "Idempotency-Key: $(uuidv7)" \
      --data "$json" --max-time 20)
    POST_BODY=$(cat /tmp/opencode/seed_resp.json)
    if [ "$POST_STATUS" = 429 ] || [ "$POST_STATUS" -ge 500 ] 2>/dev/null; then
      sleep 2
      continue
    fi
    break
  done
}

ok() { [ "$POST_STATUS" = 200 ] || [ "$POST_STATUS" = 201 ]; }

report_fail() {
  FAILURES=$((FAILURES + 1))
  echo "  FAIL [$POST_STATUS] $1" >&2
  echo "$POST_BODY" | head -c 300 >&2; echo >&2
}

# =============================================================================
# Data pools — real-world Indonesian konveksi/garment ecosystem
# =============================================================================

# city|province|postal
CITIES=(
  "Bandung|Jawa Barat|40115" "Bandung|Jawa Barat|40286" "Bandung|Jawa Barat|40292"
  "Cimahi|Jawa Barat|40521" "Jakarta Selatan|DKI Jakarta|12190"
  "Jakarta Selatan|DKI Jakarta|12730" "Jakarta Barat|DKI Jakarta|11220"
  "Jakarta Timur|DKI Jakarta|13930" "Jakarta Pusat|DKI Jakarta|10110"
  "Tangerang Selatan|Banten|15310" "Tangerang|Banten|15111"
  "Bekasi|Jawa Barat|17112" "Depok|Jawa Barat|16411" "Bogor|Jawa Barat|16143"
  "Sukabumi|Jawa Barat|43114" "Tasikmalaya|Jawa Barat|46115"
  "Semarang|Jawa Tengah|50241" "Surakarta|Jawa Tengah|57141"
  "Yogyakarta|DI Yogyakarta|55223" "Sleman|DI Yogyakarta|55581"
  "Surabaya|Jawa Timur|60275" "Sidoarjo|Jawa Timur|61212"
  "Malang|Jawa Timur|65112" "Gresik|Jawa Timur|61111"
  "Medan|Sumatera Utara|20112" "Pekanbaru|Riau|28127"
  "Palembang|Sumatera Selatan|30111" "Bandar Lampung|Lampung|35115"
  "Makassar|Sulawesi Selatan|90111" "Manado|Sulawesi Utara|95112"
  "Denpasar|Bali|80111" "Kuta|Bali|80361"
  "Balikpapan|Kalimantan Timur|76112" "Banjarmasin|Kalimantan Selatan|70111"
  "Pontianak|Kalimantan Barat|78112"
)

STREETS=(
  "Cihampelas" "Merdeka" "Gatot Subroto" "Diponegoro" "Ahmad Yani"
  "Jend. Sudirman" "M.H. Thamrin" "Gajah Mada" "Hayam Wuruk" "Raya Bogor"
  "Raya Bekasi" "Industri Selatan" "Asia Afrika" "Braga" "Dago"
  "Setiabudi" "Pasteur" "Soekarno Hatta" "Pahlawan" "R.A. Kartini"
  "Melati" "Kenanga" "Anggrek" "Cendana" "Flamboyan"
  "Buah Batu" "Cibaligo" "Peta Selatan" "Kaliurang" "Palagan Tentara Pelajar"
  "Mayjend Sungkono" "Tanjung Duren" "Kramat Raya" "Pramuka" "Salemba Raya"
)

FIRST_NAMES=(
  "Adi" "Agus" "Andi" "Anton" "Ari" "Bayu" "Budi" "Bagus" "Citra" "Dewi"
  "Dedi" "Dimas" "Eka" "Fajar" "Galih" "Gita" "Hendra" "Hadi" "Ika" "Iwan"
  "Joko" "Kartika" "Lestari" "Maya" "Made" "Nia" "Nurul" "Okta" "Putra" "Putri"
  "Rian" "Rizky" "Rina" "Sari" "Siti" "Surya" "Teguh" "Tri" "Wahyu" "Wulan"
  "Yanto" "Yuni" "Yoga" "Zulfikar" "Bagas" "Bima" "Candra" "Danu" "Ersa" "Feri"
)

LAST_NAMES=(
  "Santoso" "Wijaya" "Nugroho" "Pratama" "Saputra" "Hidayat" "Permana"
  "Setiawan" "Kurniawan" "Gunawan" "Wibowo" "Firmansyah" "Ramadhan" "Maulana"
  "Hartono" "Susanto" "Halim" "Kusuma" "Purnomo" "Sihombing" "Simanjuntak"
  "Pane" "Ginting" "Purba" "Maharani" "Anggraini" "Utami" "Rahayu" "Fitriani"
  "Handayani" "Wulandari" "Novita" "Safitri" "Sukmana" "Sanjaya" "Prasetyo"
  "Atmaja" "Wibisono" "Sinaga" "Tanjung"
)

# B2B name parts: PT/CV/UD + core + suffix
B2B_CORES=(
  "Adinata" "Bahana" "Cendana" "Garda" "Harapan" "Karya" "Luhur" "Mandala"
  "Pelita" "Rahayu" "Sentosa" "Tunggal" "Udayana" "Wisesa" "Anugerah"
  "Bakti" "Cahaya" "Duta" "Elok" "Fajar" "Gemilang" "Harmoni" "Insani"
  "Kencana" "Mega" "Niaga" "Pancaran" "Rukun" "Terang" "Unggul"
  "Wahana" "Yudha" "Nirmala" "Prameswari" "Sakti"
)
B2B_SUFFIXES=(
  "Garment" "Konveksi" "Apparel" "Textile" "Tekstil" "Seragam" "Wear"
  "Kreasi Sandang" "Busana" "Persada" "Abadi" "Perkasa" "Sejahtera" "Prima"
  "Utama" "Mandiri" "Cipta Garmen" "Pesan Ayu"
)

# Community/organization names (complete names, no numbering)
COMMUNITY_NAMES=(
  "Komunitas Motor Gede Priangan" "Komunitas Lari Bandung Sans Frontiere"
  "OSIS SMA Budi Utomo" "OSIS SMP Nusantara Cendekia" "UKM Basket UNPAD"
  "UKM Sepeda ITB Strada" "Panitia Jember Fashion Carnaval" "Komunitas Vulkanizers Jakarta"
  "Komunitas Trail Runners Salak" "Komunitas Paralayang Parangtritis" "Komunitas Mancing Mania Pemuda"
  "Gereja GPIB Pniel Sekolah Minggu" "Panitia Idul Fitri Kel Sukamaju"
  "Komunitas Hijrah Bareng Bandung" "SMA Kristen Kalvari Alumni" "Komunitas Lari Pagi Semarang"
  "Klub Sepakbola Putra Timur" "Akademi Sekretaria Budi Luhur" "Komunitas Motor Vespa Matic Malang"
  "Panitia Wisuda Universitas Mulia" "Komunitas Sepeda Gunung Salak" "UKM Futsal Mahasiswa Stikom"
  "Panitia Anniversary Kampung Cikini" "Komunitas Jelajah Batik Pekalongan"
  "Gempita Choir Community" "Komunitas Panjat Tebing Cliffhanger" "Rohani Katolik KKA St Antonius"
  "Panitia Lomba 17 Agustus RW 07" "Komunitas Baca Qur'an Raudhatul Jannah"
  "KKN Tematik Desa Cibeureum"
)

# Retail names (complete names)
RETAIL_NAMES=(
  "Distro Sabang Streetwear" "Toko Kaos Polos Bandros" "Katoena Brand Lokal"
  "Threads Corner Sudirman" "Gudang Kaos Gede" "Distro Sultex Thamrin"
  "Ragam Kaos Kediri" "Erry Store Tunjungan" "Distro Ambience Malang"
  "Toko Seragam Burhan" "Batik Larissa Putri" "Rieens Apparel Store"
  "Solas Sport House" "Distro Seven INC" "Toko Aneka Jersey Pekanbaru"
  "Monica Sportwear" "Toko Keren Kaos Palembang" "Distro Batik Prameswari"
  "Oceanseven Clothing Makassar" "Toko Kaos Muslim Anak Shaleha"
  "Massimo Jeans Store" "Distro Kaka Denim Pontianak" "Toko Kemeja Kerja Pak Barda"
  "Vitro Clothing Denpasar" "Toko Grosir Kaos Amanah" "Grand Celana Depot"
  "Aneka Jaket Parkit" "Distro Konveksi Mini Yogyakarta" "Toko Olshop Barokah Blitar"
  "Cateran Cloth Surabaya" "Toko Seragam Osis Madiun" "Distro Uso Sport"
  "Revantera Shop Bandung" "Toko Kaos Keluarga Bahagia" "Distro Zandra Bogor"
  "Metro Konveksi Retail Medan" "Tokopedia Seller Rifqi Store" "Blitz Apparel Outlet"
)

# Notes pools per category (empty string allowed)
NOTES_B2B=(
  "PO rutin tiap tanggal 25, kirim ke gudang cabang."
  "Selalu minta revisi desain mendadak, wajib approval tertulis via WA."
  "Pembayaran termin 50 persen setelah sample disetujui."
  "Sensitif soal warna, minta lab dipuh sebelum produksi massal."
  "Vendor seragam karyawan sejak 2019, kontrak tahunan."
  "Permintaan invoice pajak selalu atas nama PT induk."
  "Kadang ambil bahan sendiri, harga dihitung jasa jahit saja."
  "Pic produksi sering ganti, pastikan PO tertulis resmi."
  "Minta potongan harga kalau ambil di atas 300 pcs per desain."
  "Jadwal kirim harus sebelum tutup buku akhir bulan."
  ""
  ""
)

NOTES_COMMUNITY=(
  "Order jersey menjelang event tahunan, biasanya di atas 150 pcs."
  "Desain sering berganti panitia, konfirmasi via grup WA."
  "Anggota suka ganti ukuran mendadak, siapkan size run longgar."
  "Biasanya DP kolektif dari bendahara, sisa saat barang datang."
  "Sudah tiga kali order, selalu lunas dimuka."
  "Sering minta sampel kain dulu sebelum deal."
  ""
  ""
)

NOTES_RETAIL=(
  "Ambil stok mingguan, mix ukuran sesuai permintaan."
  "Harga grosir berlaku di atas 24 pcs per model."
  "Suka tanya-nanya lama tapi serius kalau sudah deal."
  "Pembayaran tunai di tempat, jangan kirim tanpa konfirmasi."
  "Retur boleh maksimal 3 hari kalau salah ukuran."
  "Pelanggan langganan kaos polos, ambil hampir tiap bulan."
  ""
  ""
)

NOTES_BLACKLIST=(
  "Tunggakan 2 invoice, selesaikan dulu sebelum order baru."
  "Bermasalah pada pembayaran DP, status ditinjau ulang."
  "Batal order mendadak dua kali tanpa kabar."
  "Sengketa kualitas batch terakhir, hubungi owner sebelum approve."
)

NOTES_ARCHIVED=(
  "Diarsipkan setelah event tahunan selesai."
  "Tidak ada orderan dalam 12 bulan terakhir."
  "Pindah alamat, kontak lama tidak aktif."
  "Kuliah angkatan lulus, tidak ada lanjutan order."
)

LABEL_B2B=("Kantor Pusat" "Workshop Produksi" "Gudang" "Showroom" "Kantor Cabang" "Gudang Bahan")
LABEL_RETAIL=("Toko" "Toko Pusat" "Gudang Stok" "Rumah" "Workshop" "Kios Pasar")
LABEL_COMMUNITY=("Sekretariat" "Kantor Panitia" "Rumah Ketua" "Rumah Bendahara" "Kampus" "Sekolah")

# =============================================================================
# Customer generation
# =============================================================================

declare -A USED_PHONES

gen_phone() {
  local prefixes=("0812" "0813" "0821" "0822" "0823" "0851" "0852" "0853" "0855" "0856" "0857" "0858" "0877" "0878" "0895" "0896" "0899")
  local p num
  while :; do
    p=${prefixes[RANDOM % ${#prefixes[@]}]}
    num=$(printf '%s%08d%d' "$p" $(( RANDOM % 90000000 + 10000000 )) $(( RANDOM % 10 )))
    num="${num:0:12}"
    if [ -z "${USED_PHONES[$num]:-}" ]; then
      USED_PHONES[$num]=1
      echo "$num"
      return
    fi
  done
}

gen_pic_name() {
  local title="" f l
  f=$(rpick FIRST_NAMES)
  l=$(rpick LAST_NAMES)
  case $(rnd 3) in
    1) [ $((RANDOM % 2)) -eq 0 ] && title="Bapak " || title="Ibu " ;;
  esac
  echo "${title}${f} ${l}"
}

gen_street() {
  local s num r
  s=$(rpick STREETS)
  num=$(( (RANDOM % 240) + 2 ))
  r=$(rnd 4)
  case $r in
    1) echo "Jl. $s Blok C$(( RANDOM % 60 + 1 )) No. $num" ;;
    2) printf 'Jl. %s No. %d RT %02d/RW %02d' "$s" "$num" $(( RANDOM % 9 + 1 )) $(( RANDOM % 15 + 1 )) ;;
    3) echo "Jl. $s KM $(( RANDOM % 18 + 1 )) No. $num" ;;
    *) echo "Jl. $s No. $num" ;;
  esac
}

pick_category() {
  local r=$(( RANDOM % 100 ))
  if   [ $r -lt 35 ]; then echo "b2b"
  elif [ $r -lt 60 ]; then echo "community"
  else echo "retail"
  fi
}

pick_status() {
  local r=$(( RANDOM % 100 ))
  if   [ $r -lt 78 ]; then echo "active"
  elif [ $r -lt 93 ]; then echo "archived"
  else echo "blacklisted"
  fi
}

gen_customer_name() {
  local cat=$1 r
  r=$(( RANDOM % 100 ))
  case $cat in
    b2b)
      local cores=("PT" "CV" "UD")
      local pre=${cores[RANDOM % 3]}
      if [ $r -lt 25 ]; then
        # two-word business: PT Adinata Garment Sentosa
        echo "$pre $(rpick B2B_CORES) $(rpick B2B_SUFFIXES) $(rpick B2B_CORES)"
      else
        echo "$pre $(rpick B2B_CORES) $(rpick B2B_SUFFIXES)"
      fi
      ;;
    community) echo "$(rpick COMMUNITY_NAMES)" ;;
    retail)    echo "$(rpick RETAIL_NAMES)" ;;
  esac
}

gen_email() {
  # 30 percent empty
  if [ $(( RANDOM % 100 )) -lt 30 ]; then echo ""; return; fi
  local cat=$1 name=$2 slug d
  slug=$(echo "$name" | tr '[:upper:]' '[:lower:]' | sed 's/[^a-z0-9 ]//g' | awk '{for(i=1;i<=2&&i<=NF;i++)printf "%s%s",$i,(i<2&&NF>1?".":"")}')
  case $cat in
    b2b)
      d=("co.id" "co.id" "id" "com")
      echo "purchasing@${slug}.${d[RANDOM % 4]}"
      ;;
    community)
      d=("gmail.com" "gmail.com" "yahoo.co.id")
      echo "${slug}.${RANDOM}@${d[RANDOM % 3]}"
      ;;
    *)
      d=("gmail.com" "gmail.com" "yahoo.co.id" "outlook.com")
      echo "${slug}@${d[RANDOM % 4]}"
      ;;
  esac
}

build_address_json() {
  # $1=label $2=street $3=city $4=province $5=postal $6=is_default(true/false)
  local pic phone
  pic=$(gen_pic_name)
  phone=$(gen_phone)
  printf '{"label":"%s","recipient_name":"%s","recipient_phone":"%s","street":"%s","city":"%s","province":"%s","postal_code":"%s","is_default":%s}' \
    "$1" "$pic" "$phone" "$2" "$3" "$4" "$5" "$6"
}

pick_label() {
  local cat=$1
  case $cat in
    b2b) rpick LABEL_B2B ;;
    community) rpick LABEL_COMMUNITY ;;
    *) rpick LABEL_RETAIL ;;
  esac
}

build_customer_json() {
  local cat=$1 status=$2 name=$3
  local city province postal phone email notes
  IFS='|' read -r city province postal <<< "$(rpick CITIES)"
  phone=$(gen_phone)
  email=$(gen_email "$cat" "$name")

  # notes by status first, then category
  if [ "$status" = blacklisted ]; then notes=$(rpick NOTES_BLACKLIST)
  elif [ "$status" = archived ]; then notes=$(rpick NOTES_ARCHIVED)
  else
    case $cat in
      b2b) notes=$(rpick NOTES_B2B) ;;
      community) notes=$(rpick NOTES_COMMUNITY) ;;
      *) notes=$(rpick NOTES_RETAIL) ;;
    esac
  fi

  local addrs n_addresses is_default label street city2 province2 postal2
  n_addresses=1
  if [ $(( RANDOM % 100 )) -lt 30 ]; then n_addresses=2; fi

  # alamat pertama selalu default; alamat kedua (jika ada) non-default
  is_default=true
  label=$(pick_label "$cat")
  street=$(gen_street)
  addrs="[$(build_address_json "$label" "$street" "$city" "$province" "$postal" "$is_default")]"

  if [ "$n_addresses" = 2 ]; then
    IFS='|' read -r city2 province2 postal2 <<< "$(rpick CITIES)"
    addrs="${addrs%]},$(build_address_json "$(pick_label "$cat")" "$(gen_street)" "$city2" "$province2" "$postal2" false)]"
  fi

  printf '{"name":"%s","phone":"%s","email":"%s","category":"%s","status":"%s","notes":"%s","addresses":%s}' \
    "$name" "$phone" "$email" "$cat" "$status" "$notes" "$addrs"
}

# =============================================================================
# Phase 1: customers
# =============================================================================

declare -A USED_NAMES

seed_customers() {
  local total_before
  total_before=$(api_get "/api/v1/crm/customers?per_page=1" | jq -r '.meta.total')
  if [ "${total_before:-0}" -ge "$COUNT_CUSTOMERS" ] 2>/dev/null; then
    echo "Phase 1: customers already seeded ($total_before). Skip."
    return 0
  fi
  if [ "${total_before:-0}" -gt 0 ] 2>/dev/null; then
    echo "Phase 1: found $total_before existing customers, topping up to $COUNT_CUSTOMERS."
  fi

  local i name cat status json attempts
  for ((i = total_before + 1; i <= COUNT_CUSTOMERS; i++)); do
    # unique name retry loop
    attempts=0
    while :; do
      cat=$(pick_category)
      status=$(pick_status)
      name=$(gen_customer_name "$cat")
      if [ -z "${USED_NAMES[$name]:-}" ]; then
        USED_NAMES[$name]=1
        break
      fi
      attempts=$((attempts + 1))
      [ "$attempts" -ge 15 ] && { USED_NAMES[$name]=1; break; }  # accept dup after many tries
    done

    json=$(build_customer_json "$cat" "$status" "$name")
    post_json "/api/v1/crm/customers" "$json"
    if ok; then
      echo "  [$i/$COUNT_CUSTOMERS] OK  $name ($cat/$status)"
    else
      report_fail "$name"
    fi
    sleep "$SLEEP_BETWEEN"
  done
}

# =============================================================================
# Phase 2: surcharges (all scopes: per_size, per_item, per_order)
# =============================================================================

# name|scope|amount|description
SURCHARGE_DATA=(
  "Ukuran XXL Kaos Katun|per_size|12000|Tambahan kain dan penyesuaian pola untuk ukuran XXL."
  "Ukuran 3XL Kaos Katun|per_size|18000|Tambahan kain dan penyesuaian pola untuk ukuran 3XL."
  "Ukuran 4XL Kaos Katun|per_size|26000|Tambahan kain dan pola khusus ukuran 4XL."
  "Ukuran 5XL Kaos Katun|per_size|35000|Tambahan kain dan pola khusus ukuran 5XL."
  "Ukuran 6XL Big Size|per_size|45000|Pola potong khusus big size di atas 5XL."
  "Big Size Custom Pattern|per_size|55000|Pembuatan pola khusus sesuai lingkar badan pelanggan."
  "Ukuran Anak 4-7 Tahun|per_size|5000|Penyesuaian pola dan kain untuk ukuran anak usia 4-7 tahun."
  "Ukuran Anak 8-12 Tahun|per_size|6000|Penyesuaian pola dan kain untuk ukuran anak usia 8-12 tahun."
  "Jersey Goalkeeper Extended|per_size|20000|Ukuran extended lengan panjang untuk kiper."
  "Dress Maxi Ukuran Besar|per_size|22000|Tambahan meteran kain untuk dress maxi di atas ukuran L."
  "Jaket Oversize Unisex|per_size|16000|Pola oversize dengan tambahan kain 0.4 meter."
  "Seragam Sekolah Ukuran Dewasa|per_size|10000|SMA/almamater ukuran dewasa di atas standar pabrik."
  "Kemeja Big Size Lengan Panjang|per_size|24000|Tambahan kain untuk kemeja big size lengan panjang."
  "Polo Big Size|per_size|15000|Tambahan kain rib dan badan untuk polo big size."
  "Hoodie Ukuran 3XL|per_size|28000|Tambahan kain fleece dan hood besar."
  "Celana Big Size Pinggang 44|per_size|20000|Tambahan meteran bahan celana pinggang 44 ke atas."
  "Abaya/Gamis Ukuran Jumbo|per_size|32000|Tambahan kain untuk gamis ukuran jumbo."
  "Kaos Lengan Panjang Ukuran XXL|per_size|13000|Kaos lengan panjang XXL, tambahan badan dan lengan."
  "Kaos Oversize Ukuran XXL|per_size|14000|Tambahan kain untuk potongan oversize pada XXL."
  "Kaos Drop Shoulder Ukuran XXL|per_size|12000|Pola drop shoulder dengan tambahan lebar badan untuk XXL."
  "Ukuran 3XL Bahan Polyester|per_size|17000|Tambahan kain polyester untuk 3XL."
  "Jersey Sepeda Ukuran XXL|per_size|12000|Jersey sepeda XXL dengan tambahan kain dry-fit."
  "Seragam Kerja Ukuran XXXL|per_size|25000|Drill/polyester XXXL untuk seragam lapangan."
  "Rompi Ukuran XXL|per_size|15000|Tambahan kain rompi waterproof XXL."
  "Upgrade Kain CVC 24s|per_item|9000|Upgrade bahan dasar dari combed 30s ke CVC 24s lebih tebal."
  "Upgrade Kain Combed 20s|per_item|12000|Bahan combed 20s super tebal untuk kaos premium."
  "Upgrade Kain Dry-Fit Import|per_item|15000|Kain micro polyester import yang lebih halus dan dingin."
  "Kerah Polo Wangki|per_item|8000|Tambahan kerah wangki dan plaket kancing."
  "Kerah Shanghai|per_item|7000|Kerah shanghai tanpa lipatan, finishing rapi."
  "Hood Fleece Tambahan|per_item|13000|Tambahan hood fleece dengan drawstring."
  "Saku Dada Kiri|per_item|4000|Tambahan saku dada kiri dengan jahitan lipat ganda."
  "Saku Samping Celana|per_item|5000|Tambahan saku samping dalam pada celana kerja."
  "Resleting Saku Depan|per_item|6000|Pasang resleting YKK pada saku depan."
  "Bordir Logo Dada|per_item|8500|Bordir logo hingga 10 ribu jarum, lokasi dada kiri."
  "Bordir Logo Punggung|per_item|15000|Bordir punggung hingga 30 ribu jarum."
  "Sablon Plastisol Full Color|per_item|7000|Sablon plastisol full color A3."
  "Sablon Discharge|per_item|10000|Sablon discharge meresap ke serat, halus tidak timbul."
  "Sablon Waterbased|per_item|8000|Sablon waterbased lembut dan aman untuk kulit sensitif."
  "Cetak DTF Full Print|per_item|9000|Cetak DTF full warna untuk desain detail."
  "Cetak DTG Satuan|per_item|25000|Direct to garment untuk produksi satuan tanpa film."
  "Sublimasi Full Print|per_item|20000|Sublimasi menyeluruh untuk jersey dan kaos dry-fit."
  "Jahitan Flatlock|per_item|6500|Jahitan flatlock halus khas jersey olahraga."
  "Jahitan Double Needle|per_item|4000|Penguatan jahitan double needle di bagan dan lengan."
  "Jahitan Rantai Bawahan|per_item|3500|Finishing bawahan jahitan rantai anti luntur."
  "Label Woven Custom|per_item|1800|Label tenun custom brand di bagian tengkuk."
  "Hangtag Kartu Custom|per_item|1200|Hangtag kartu 260gsm dengan tali plastik."
  "Polybag Satuan Printed|per_item|900|Polybag printed per item dengan logo brand."
  "Inner Box Kemasan|per_item|1500|Kotak kemasan inner untuk retail packaging."
  "Tambalan Patch / Tambal Saron|per_item|5500|Patch bordi dijahit di bagian dada atau lengan."
  "Kancing Kayu Custom|per_item|2500|Pergantian kancing kayu custom untuk kemeja."
  "Kancing Mutiara Premium|per_item|3000|Kancing mutiara premium untuk blouse."
  "Zipper YKK Full|per_item|9000|Pergantian zipper standard ke YKK penuh."
  "Kain Tarpaulin Lapis Dalam|per_item|8500|Lapisan dalam tarpaulin untuk jaket anti angin."
  "Lining Hyget|per_item|6000|Lapisan lining hyget untuk jaket dan gamis."
  "Kain Roman Tambahan|per_item|7000|Bahan roman premium untuk kemeja flanel."
  "Ujung Lengan Rib|per_item|3000|Tambahan rib di ujung lengan untuk kaos rajut."
  "Gum Lining/Struktur Kerah|per_item|2200|Penguatan struktur kerah dengan gum lining."
  "Cucukan Payet Manik|per_item|12000|Pemasangan payet dan manik manual per lusin."
  "Sablon High Density|per_item|11000|Sablon high density timbul 3D."
  "Sablon Glow in the Dark|per_item|13000|Tinta glow in the dark untuk aksen desain."
  "Sablon Gold/Silver Foil|per_item|14000|Foil metalik emas atau perak dengan press panas."
  "Bordir 3D Foam|per_item|9500|Bordir timbul 3D foam untuk logo tebal."
  "Express 1 Hari Kerja|per_order|400000|Prioritas antrean, selesai dalam 1 hari kerja (maks 200 pcs)."
  "Express 3 Hari Kerja|per_order|180000|Prioritas antrean produksi selesai 3 hari kerja."
  "Express 5 Hari Kerja|per_order|100000|Percepatan produksi selesai 5 hari kerja."
  "Biaya Setup Film Sablon|per_order|75000|Pembuatan film dan afdruk screen per desain."
  "Biaya Setup Bordir (Punching)|per_order|120000|Digitizing file bordir dan setup mesin per desain."
  "Biaya Desain Mockup Custom|per_order|150000|Jasa desain mockup profesional 3 revisi."
  "Order di Bawah MOQ|per_order|100000|Biaya tambahan untuk order di bawah minimum order 24 pcs."
  "Sample Approval Fisik|per_order|250000|Pembuatan sampel fisik untuk approval sebelum produksi."
  "Lembur Produksi Weekend|per_order|350000|Eksekusi produksi pada hari Sabtu-Minggu."
  "Packing Krat Kayu Ekspor|per_order|200000|Pengemasan krat kayu untuk pengiriman luar pulau."
  "QC AQL Sampling 2.5|per_order|300000|Inspeksi acak standar AQL 2.5 dengan laporan."
  "Reprint Beda Warna|per_order|250000|Biaya produksi ulang karena warna tidak sesuai approval."
  "Ganti Bahan Mendadak|per_order|150000|Perubahan spesifikasi bahan setelah PO dikonfirmasi."
  "Label Kain Care Instructions|per_order|50000|Pembuatan label perawatan kain per batch."
  "Biaya Ongkir Luar Jawa DDP|per_order|450000|Pengiriman DDP ke luar Jawa ditanggung vendor."
  "Garment Wash Enzim|per_order|125000|Proses pencucian enzim untuk soft feel per batch."
  "Garment Wash Stone|per_order|175000|Stone wash untuk efek faded pada denim dan canvas."
  "Pre-shrink Treatment|per_order|100000|Perlakuan anti menyusut sebelum penjahitan."
  "Anti Bacterial Coating|per_order|220000|Coating antibakteri untuk seragam medis dan olahraga."
  "UV Protection Coating|per_order|190000|Coating anti UV untuk jersey luar ruangan."
  "Biaya Storage Gudang|per_order|75000|Penyimpanan barang jadi lebih dari 14 hari."
  "Biaya Handling Fragile|per_order|85000|Penanganan khusus untuk aplikasi payet dan manik."
  "Tag EAS Security|per_order|60000|Pemasangan security tag untuk retail partner."
  "Sorting Ukuran per Toko|per_order|90000|Sortir dan pack per toko tujuan untuk dropship retail."
  "Kartu Garansi & Booklet|per_order|55000|Pembuatan kartu garansi dan booklet brand."
  "Setrika Uap 2 Sisi|per_order|45000|Finishing setrika uap dua sisi per batch."
  "Steam Perfume Finishing|per_order|65000|Finishing uap dengan pewangi garment."
  "Foto Produk Katalog|per_order|275000|Sesi foto produk untuk katalog digital."
  "Video Produksi Proses|per_order|400000|Dokumentasi video proses produksi untuk konten brand."
  "Biaya Matriks Sablon Baru|per_order|95000|Registrasi matriks untuk desain sablon baru."
  "Biaya Tes Tarik Jahitan|per_order|70000|Uji tarik jahitan untuk sertifikasi seragam kerja."
  "Biaya Manual Book Packing|per_order|35000|Cetak manual book per batch pengiriman."
  "Fee Konsinyera Gudang|per_order|120000|Biaya penitipan stok di gudang retail partner."
  "Upgrade Polybag Ziplock|per_order|40000|Ganti polybag biasa ke ziplock per batch."
  "Jahit Manual Tangan Aplikasi|per_order|300000|Aplikasi dijahit manual untuk item premium."
  "Biaya Rush Sample Ekspedisi|per_order|130000|Pengiriman sampel kilat via kurir instan."
  "Biaya Aktifkan Desain Lama|per_order|60000|Reaktivasi file desain dan film dari arsip."
  "Fee Desain Custom Exclusive|per_order|500000|Desain eksklusif dengan hak pakai penuh untuk brand."
  "Biaya Antrian Prioritas Ramadan|per_order|200000|Prioritas antrean musim Ramadan (kapasitas terbatas)."
  "Biaya Produksi Akhir Tahun|per_order|150000|Surcharge musim puncak Desember-Januari."
  "Biaya Loading Bongkar Manual|per_order|80000|Bongkar muat manual untuk pengiriman luar gudang."
)

seed_surcharges() {
  local total_before
  total_before=$(api_get "/api/v1/crm/surcharges?per_page=1" | jq -r '.meta.total')
  if [ "${total_before:-0}" -ge "$COUNT_SURCHARGES" ] 2>/dev/null; then
    echo "Phase 2: surcharges already seeded ($total_before). Skip."
    return 0
  fi

  local i line name scope amount desc json
  local n=${#SURCHARGE_DATA[@]}
  for ((i = total_before + 1; i <= COUNT_SURCHARGES && i <= n; i++)); do
    line=${SURCHARGE_DATA[$((i - 1))]}
    IFS='|' read -r name scope amount desc <<< "$line"
    # ~10 percent archived (biaya yang sudah tidak dipakai)
    local st=active
    if [ $(( RANDOM % 100 )) -lt 10 ]; then st=archived; fi
    json=$(printf '{"name":"%s","scope":"%s","amount":%s,"description":"%s","status":"%s"}' \
      "$name" "$scope" "$amount" "$desc" "$st")
    post_json "/api/v1/crm/surcharges" "$json"
    if ok; then
      echo "  [$i] OK  $name ($scope, Rp $amount, $st)"
    else
      report_fail "$name"
    fi
    sleep "$SLEEP_BETWEEN"
  done
}

# =============================================================================
# Phase 3: price lists
# =============================================================================

# base_name|sku_prefix|base_price|description
PRODUCT_DATA=(
  "Kaos Cotton Combed 30s|KOSCC30|52000|Bahan combed 30s 160gsm, jahitan rantai standar, siap sablon plastisol maupun DTF."
  "Kaos Cotton Combed 24s|KOSCC24|62000|Bahan combed 24s super tebal 200gsm, badan halus, cocok untuk kaos premium retail."
  "Kaos CVC 24s|KOSCVC24|55000|Campuran katun polyester CVC 24s, lebih awet untuk cuci mesin sering."
  "Kaos Polyester Dry-Fit|KOSDRY1|68000|Kain micro polyester berpori, cepat kering, cocok untuk kaos olahraga harian."
  "Jersey Bola Sublimasi|JRYBOLA|89000|Full sublimasi, bebas desain nama dan nomor punggung, jahitan flatlock."
  "Jersey Running Dry-Fit Milano|JRYRUNN|95000|Kain dry-fit Milano anti-UV, jahitan flatlock, sublimasi full color."
  "Jersey Sepeda Full Sublimasi|JRYSEPD|105000|Potongan race fit, kain ripstop elastis, zipper belakang kantong."
  "Kaos Kiper Goalkeeper|JRYGOALK|115000|Kain foamed lengan panjang, padding siku dan dada."
  "Kemeja Flanel Katun|KMJFLANL|125000|Flanel katun carded, kancing mutiara, saku dada kiri."
  "Kemeja Oxford Lengan Pendek|KMJOXFRD|118000|Oxford yarn dyed, potongan regular fit, jahitan double needle."
  "Kemeja Kerja Drill Lengan Panjang|KMJDRILL|132000|Drill polyester katun tebal, tahan kerja lapangan, saku resleting."
  "Seragam Kerja Polyester Drill|SRGDRILL|98000|Drill 240gsm, badan longgar, cocok untuk seragam pabrik dan gudang."
  "Seragam Lapangan Tipolok|SRGTIPLK|92000|Bahan tipolok atau twill, kerah Shanghai, lengan bisa digulung."
  "Seragam SD Putih Merah|SRGSDPMT|55000|Katun putih dan merah, jahitan kuat untuk aktivitas anak."
  "Seragam SMP Putih Biru|SRGSMPBT|62000|Katun polyester putih biru, potongan baku sekolah."
  "Almamater SMA Navy|SRGALMNT|78000|Kain navy thick dril, bordir almamater dada kiri."
  "Polo Lacoste CVC|PLSLACOS|85000|Kain lacoste CVC, kerah rib anti melar, tiga kancing."
  "Polo Pique Cotton|PLSPIQUE|78000|Pique katun import, potongan slim fit."
  "Hoodie Fleece 320gsm|HDFLEECE|155000|Fleece 320gsm, drawstring flat, saku kanguru."
  "Sweater Crewneck Rajut|SWRCREWN|135000|Rajut cotton fleece, cuff rib, tanpa hood."
  "Jaket Bomber Taslan|JKTBOMBR|195000|Taslan waterproof, lining dalam, resleting YKK."
  "Jaket Windbreaker Parasut|JKTWINDB|165000|Parasut ringan anti angin, bisa dilipat jadi pouch."
  "Jaket Denim Regular|JKTDENIM|185000|Denim 12oz non-stretch, kancing logam antique."
  "Rompi Outdoor Waterproof|RMPOUTDR|145000|Taslan coating, banyak saku, reflektor malam."
  "Kaos Pair Keluarga|KOSPAIRK|58000|Combed 30s, tersedia ukuran dewasa dan anak dalam satu paket."
  "Batik Kerja Slim Fit|BTKSLIMF|145000|Batik cap kombinasi tulis, potongan slim fit."
  "Gamis Jersey Umbrella|GMSJERSE|165000|Jersey umbrella jatuh, dalaman hyget."
  "Celana Chinos Twill|CELCHINS|135000|Twill stretch, potongan taper, resleting YKK."
  "Celana Kerja Drill|CELDRILL|118000|Drill tebal dengan saku samping dalam dan loop alat."
  "Totebag Canvas 12oz|TOTCANVS|42000|Canvas 12oz saku depan, jahitan silang bahu."
  "Sarung Bantal Promosi|SRGBNTLP|38000|Bludru atau katun, resleting tersembunyi, size 40x40."
  "Bandana Microfiber|BNDMICRO|25000|Microfiber sejuk, sablon sublimasi satu sisi."
  "Topi Bordir Twill|TPIBORDR|32000|Twill depan, bordir 6 ribu jarum, strap metal."
)

# nama price list per kategori customer
PLNAMES_B2B=(
  "Daftar Harga Seragam Kerja 2026" "Kontrak Harga Seragam Karyawan"
  "Price List Pengadaan Korporat" "Daftar Harga Vendor Resmi"
  "Paket Seragam Operasional" "Harga Kontrak Semester I"
  "Daftar Harga Seragam Divisi Lapangan" "Price List Seragam Promosi Perusahaan"
  "Harga Kesepakatan Produksi Rutin" "Daftar Harga Merchandise Karyawan"
)
PLNAMES_COMMUNITY=(
  "Price List Jersey Event" "Daftar Harga Jersey Komunitas"
  "Harga Paket Seragam Event" "Paket Jersey Tournament"
  "Daftar Harga Panitia dan Peserta" "Price List Kaos Komunitas"
  "Harga Jersey Kompetisi Musim Ini" "Daftar Harga Seragam Kegiatan"
)
PLNAMES_RETAIL=(
  "Price List Distro Grosir" "Daftar Harga Kaos Retail"
  "Harga Stok Mingguan" "Price List Reseller"
  "Daftar Harga Kaos Polos dan Print" "Harga Dropship Satuan"
  "Daftar Harga Refresh Stok Bulanan" "Price List Endorse dan Bundling"
)

PLDESCS=(
  "Berlaku untuk order tahun berjalan, harga belum termasuk biaya tambahan khusus."
  "Harga kontrak setelah negosiasi; perubahan desain dihitung terpisah."
  "Harga sudah termasuk finishing standar dan polybag polos."
  "Minimum order sesuai tier; di bawah itu kena surcharge khusus."
  "Harga khusus pelanggan kontrak, tidak berlaku untuk pembelian satuan."
  "Pembayaran DP 50 persen, pelunasan saat barang diterima."
  "Harga dapat berubah mengikuti harga bahan baku pasar."
)

load_customer_refs() {
  CUST_IDS=(); CUST_CATS=()
  local page data
  for page in 1 2; do
    data=$(api_get "/api/v1/crm/customers?per_page=100&page=$page")
    while IFS='|' read -r cid cat; do
      [ -z "$cid" ] && continue
      CUST_IDS+=("$cid"); CUST_CATS+=("$cat")
    done < <(echo "$data" | jq -r '.data[] | "\(.id)|\(.category)"')
  done
  echo "Loaded ${#CUST_IDS[@]} customer refs."
}

load_surcharge_refs() {
  SRG_IDS=()
  local page data
  for page in 1 2; do
    data=$(api_get "/api/v1/crm/surcharges?per_page=100&page=$page")
    while IFS= read -r sid; do
      [ -z "$sid" ] && continue
      SRG_IDS+=("$sid")
    done < <(echo "$data" | jq -r '.data[] | select(.status=="active" and .scope!="per_order") | .id')
  done
  echo "Loaded ${#SRG_IDS[@]} usable surcharge refs (active, per_size/per_item)."
}

# Tiers: min_qty=1 wajib, lalu 1-3 tier naik dengan harga menurun (dibulatkan ke 500)
build_tiers_json() {
  local base=$1
  local q p json
  json=$(printf '{"min_qty":1,"unit_price":%s}' "$base")
  local qtys=(12 24 50 100 300) chosen=()
  for q in "${qtys[@]}"; do
    [ $(( RANDOM % 100 )) -lt 45 ] && chosen+=("$q")
  done
  [ ${#chosen[@]} -eq 0 ] && chosen+=(12)
  local k=1
  for q in "${chosen[@]}"; do
    p=$(awk -v b="$base" -v k="$k" 'BEGIN{r=b*0.93**k/500; printf "%d", int(r+0.5)*500}')
    [ "$p" -lt 2000 ] && p=2000
    json="$json,$(printf '{"min_qty":%s,"unit_price":%s}' "$q" "$p")"
    k=$((k + 1))
  done
  echo "$json"
}

# 1-3 surcharge acak (unik), atau [] 15 persen
build_surcharge_ids_json() {
  local used=() n i idx sid out="" first=1
  if [ $(( RANDOM % 100 )) -lt 15 ] || [ ${#SRG_IDS[@]} -eq 0 ]; then
    echo "[]"; return
  fi
  n=$(( (RANDOM % 3) + 1 ))
  for ((i = 0; i < n; i++)); do
    idx=$(( RANDOM % ${#SRG_IDS[@]} ))
    sid=${SRG_IDS[$idx]}
    if [[ " ${used[*]:-} " != *" $sid "* ]]; then
      used+=("$sid")
      [ $first -eq 1 ] && out="\"$sid\"" || out="$out,\"$sid\""
      first=0
    fi
  done
  if [ -z "$out" ]; then out="\"${SRG_IDS[0]}\""; fi
  echo "[$out]"
}

# Satu item JSON: $1=idx unik SKU
build_item_json() {
  local seq=$1 line name prefix base desc sku
  line=${PRODUCT_DATA[$(( RANDOM % ${#PRODUCT_DATA[@]} ))]}
  IFS='|' read -r name prefix base desc <<< "$line"
  sku=$(printf '%s-%03d' "$prefix" "$seq")
  local tiers srgids
  tiers=$(build_tiers_json "$base")
  srgids=$(build_surcharge_ids_json)
  printf '{"sku":"%s","item_name":"%s","tiers":[%s],"description":"%s","mockups":[],"surcharge_ids":%s}' \
    "$sku" "$name" "$tiers" "$desc" "$srgids"
}

# Nama price list sesuai kategori customer
pick_pl_name() {
  local cat=$1
  case $cat in
    b2b) rpick PLNAMES_B2B ;;
    community) rpick PLNAMES_COMMUNITY ;;
    *) rpick PLNAMES_RETAIL ;;
  esac
}

seed_pricelists() {
  local total_before
  total_before=$(api_get "/api/v1/crm/price-lists?per_page=1" | jq -r '.meta.total')
  if [ "${total_before:-0}" -ge "$COUNT_PRICELISTS" ] 2>/dev/null; then
    echo "Phase 3: price lists already seeded ($total_before). Skip."
    return 0
  fi

  load_customer_refs
  load_surcharge_refs
  if [ ${#CUST_IDS[@]} -eq 0 ]; then
    echo "Phase 3: no customers found, abort." >&2
    return 1
  fi

  local n=${#CUST_IDS[@]}
  local i ci cat cname custid json items item_seq st plname pldesc n_items
  for ((i = total_before + 1; i <= COUNT_PRICELISTS; i++)); do
    # distribusi merata: setiap customer minimal 1, sisanya round-robin acak
    ci=$(( (i - 1) % n ))
    custid=${CUST_IDS[$ci]}
    cat=${CUST_CATS[$ci]}
    plname=$(pick_pl_name "$cat")
    pldesc=$(rpick PLDESCS)
    st=active
    if [ $(( RANDOM % 100 )) -lt 15 ]; then st=archived; fi

    n_items=$(( (RANDOM % 4) + 2 ))   # 2..5 item
    items=""
    for ((item_seq = 1; item_seq <= n_items; item_seq++)); do
      items="$items$(build_item_json "$item_seq")"
      [ "$item_seq" -lt "$n_items" ] && items="$items,"
    done

    json=$(printf '{"customer_id":"%s","name":"%s","description":"%s","status":"%s","items":[%s]}' \
      "$custid" "$plname" "$pldesc" "$st" "$items")
    post_json "/api/v1/crm/price-lists" "$json"
    if ok; then
      echo "  [$i/$COUNT_PRICELISTS] OK  $plname -> customer#$((ci + 1)) ($n_items item, $st)"
    else
      report_fail "$plname"
    fi
    sleep "$SLEEP_BETWEEN"
  done
}






# =============================================================================
# Main (skipped when SEEDER_NO_MAIN=1, for function testing)
# =============================================================================

if [ "${SEEDER_NO_MAIN:-0}" = "1" ]; then
  return 0 2>/dev/null || exit 0
fi
mkdir -p /tmp/opencode
echo "=== SewERP API Seeder ==="
echo "Base URL : $BASE_URL"
echo "Targets  : $COUNT_CUSTOMERS customers, $COUNT_SURCHARGES surcharges, $COUNT_PRICELISTS price lists"
echo

healthz=$(api_get "/healthz" | jq -r '.status // empty' 2>/dev/null)
if [ "$healthz" != "ok" ]; then
  echo "API is not reachable at $BASE_URL (healthz failed). Abort." >&2
  exit 1
fi

seed_customers
seed_surcharges
seed_pricelists

echo
echo "=== Summary ==="
c_total=$(api_get "/api/v1/crm/customers?per_page=1" | jq -r '.meta.total')
s_total=$(api_get "/api/v1/crm/surcharges?per_page=1" | jq -r '.meta.total')
p_total=$(api_get "/api/v1/crm/price-lists?per_page=1" | jq -r '.meta.total')
echo "Customers   : $c_total"
echo "Surcharges  : $s_total"
echo "Price lists : $p_total"
echo "Failures    : $FAILURES"

if [ "${c_total:-0}" -gt 0 ]; then
  echo
  echo "Customer distribution by category/status:"
  for page in 1 2; do
    api_get "/api/v1/crm/customers?per_page=100&page=$page"
  done | jq -sr '.[].data[] | "\(.category)/\(.status)"' | sort | uniq -c
fi
if [ "${s_total:-0}" -gt 0 ]; then
  echo
  echo "Surcharge distribution by scope/status:"
  for page in 1 2; do
    api_get "/api/v1/crm/surcharges?per_page=100&page=$page"
  done | jq -sr '.[].data[] | "\(.scope)/\(.status)"' | sort | uniq -c
fi

exit 0
