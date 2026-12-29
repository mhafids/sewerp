import { createSignal } from 'solid-js';
import { at } from '@/shared/utils/at';
import { Package, Plus, Trash2, CheckCircle2, AlertTriangle, MoreVertical } from 'lucide-solid';
import {
  AppShell,
  FloatingActionBar,
  Heading,
  Text,
  CurrencyText,
  MonoCode,
  Button,
  StatusBadge,
  AdaptiveCard,
  GateStepper,
  FileCaptureInput,
  ShimmerSkeleton,
  EmptyState,
  CameraBarcodeScannerModal,
  AdaptiveSheetModal,
  ModalBody,
  ModalFooter,
  TextInput,
  Select,
  Textarea,
  SearchInput,
  NumberStepper,
  Checkbox,
  RadioGroup,
  DataTable,
  TablePagination,
  InfiniteScrollView,
  Tabs,
  TabList,
  Tab,
  TabPanel,
  Dropdown,
  DropdownTrigger,
  DropdownMenu,
  DropdownItem,
  Calendar,
  DatePicker,
  DateRangePicker,
  TimePicker,
  DateTimePicker,
  TimeDisplay,
  toast,
  LineChart,
  AreaChart,
  VerticalBarChart,
  GroupedVerticalBarChart,
  VerticalStackedBarChart,
  HorizontalBarChart,
  DonutChart,
  GaugeChart,
  Sparkline,
  type ColumnDef,
} from '@/shared/components';

interface DemoOrder {
  id: string;
  orderNumber: string;
  customer: string;
  status: string;
  total: number;
}

const DEMO_ORDERS: DemoOrder[] = [
  { id: '1', orderNumber: '1ZTI8TUUYR', customer: 'Konveksi Nusantara', status: 'in_production', total: 2550000 },
  { id: '2', orderNumber: '1ZTI8TVG16', customer: 'PT Maju Jaya', status: 'confirmed', total: 4200000 },
  { id: '3', orderNumber: '1ZTI8TX99A', customer: 'CV Karya Mandiri', status: 'ready_to_ship', total: 1850000 },
];

const ALL_DEMO_ORDERS: DemoOrder[] = Array.from({ length: 45 }, (_, idx) => {
  const base = at(DEMO_ORDERS, idx % DEMO_ORDERS.length);
  return {
    id: String(idx + 1),
    orderNumber: `${base.orderNumber.slice(0, 8)}${String(idx + 1).padStart(2, '0')}`,
    customer: `${base.customer} #${idx + 1}`,
    status: base.status,
    total: base.total + idx * 50000,
  };
});

export function ComponentsShowcase() {
  const [btnLoading, setBtnLoading] = createSignal(false);
  const [btnClicks, setBtnClicks] = createSignal(0);
  const [modalOpen, setModalOpen] = createSignal(false);
  const [scannerOpen, setScannerOpen] = createSignal(false);
  const [scannedCode, setScannedCode] = createSignal('');
  const [pwd, setPwd] = createSignal('');
  const [pwdErr, setPwdErr] = createSignal<string | undefined>(undefined);
  const [selectVal, setSelectVal] = createSignal('');
  const [notes, setNotes] = createSignal('');
  const [searchQ, setSearchQ] = createSignal('');
  const [searchApplied, setSearchApplied] = createSignal('');
  const [qty, setQty] = createSignal(3);
  const [checked, setChecked] = createSignal(false);
  const [radioVal, setRadioVal] = createSignal('all');
  const [tabVal, setTabVal] = createSignal('semua');
  const [page, setPage] = createSignal(1);
  const [tablePageSize, setTablePageSize] = createSignal(10);
  const [tableRows, setTableRows] = createSignal<DemoOrder[]>(ALL_DEMO_ORDERS.slice(0, 10));
  const [tableLoading, setTableLoading] = createSignal(false);

  const fetchTablePage = async (nextPage: number, nextSize: number) => {
    await new Promise((resolve) => setTimeout(resolve, 450));
    const start = (nextPage - 1) * nextSize;
    setTableRows(ALL_DEMO_ORDERS.slice(start, start + nextSize));
    setPage(nextPage);
    setTablePageSize(nextSize);
  };
  const [tableDensity, setTableDensity] = createSignal<'compact' | 'comfortable' | 'spacious'>('comfortable');
  const [sidebarMode, setSidebarMode] = createSignal<'rail' | 'hidden'>('rail');
  const [infItems, setInfItems] = createSignal<DemoOrder[]>(DEMO_ORDERS);
  const [infLoading, setInfLoading] = createSignal(false);
  const [infLoadingMore, setInfLoadingMore] = createSignal(false);
  const [infHasMore, setInfHasMore] = createSignal(true);
  const [infLayout, setInfLayout] = createSignal<'list' | 'grid'>('grid');
  const [pickedDate, setPickedDate] = createSignal<Date | undefined>(undefined);
  const [range, setRange] = createSignal<{ start?: Date; end?: Date }>({});
  const [timeVal, setTimeVal] = createSignal('08:00');
  const [dtVal, setDtVal] = createSignal<{ date: Date; time: string }>({ date: new Date(), time: '09:30' });
  const [dropdownAction, setDropdownAction] = createSignal('');

  const minH3 = new Date();
  minH3.setDate(minH3.getDate() + 3);

  const columns: ColumnDef<DemoOrder>[] = [
    { key: 'orderNumber', header: 'Order', sortable: true, cell: (r) => <MonoCode code={r.orderNumber} /> },
    { key: 'customer', header: 'Pelanggan', cell: (r) => <span>{r.customer}</span> },
    { key: 'status', header: 'Status', cell: (r) => <StatusBadge domain="order" status={r.status} /> },
    { key: 'total', header: 'Total', align: 'right', sortable: true, cell: (r) => <CurrencyText amount={r.total} /> },
  ];

  return (
    <AppShell sidebarCollapseMode={sidebarMode()}>
      <div class="space-y-6 pb-20 md:pb-6 min-w-0">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <Heading level={1}>SewERP Shared Components</Heading>
          <div class="flex flex-wrap gap-2">
            <StatusBadge domain="order" status="confirmed" />
            <StatusBadge domain="order" status="unknown_xyz" />
          </div>
        </div>

        {/* Section 1: Buttons & Typography */}
        <AdaptiveCard header={<Heading level={2}>Button & Typography</Heading>}>
          <div class="space-y-3">
            <div class="flex flex-wrap items-center gap-2">
              <Button
                data-testid="floor-btn"
                variant="primary"
                size="floor"
                leftIcon={<Plus class="w-4 h-4" />}
                loading={btnLoading()}
                onClick={() => {
                  setBtnClicks((c) => c + 1);
                  setBtnLoading(true);
                  setTimeout(() => setBtnLoading(false), 1500);
                }}
              >
                Catat Progres
              </Button>
              <Button variant="secondary" size="md" onClick={() => toast.success('Tersimpan')}>
                Trigger Toast
              </Button>
              <Button
                variant="outline"
                size="md"
                onClick={() =>
                  toast.fromProblemDetails({
                    title: 'Validasi Gagal',
                    status: 422,
                    detail: 'Data pesanan tidak valid',
                  })
                }
              >
                Toast RFC 7807
              </Button>
              <span data-testid="btn-clicks" class="text-xs font-mono">
                {btnClicks()}
              </span>
            </div>
            <div class="flex flex-wrap items-center gap-3">
              <CurrencyText amount={2550000} />
              <CurrencyText amount={Number.NaN} data-testid="nan-currency" />
              <MonoCode code="1zti8tuuyr" copyable />
              <TimeDisplay isoDate={new Date(Date.now() + 2 * 86400000).toISOString()} mode="deadline" />
            </div>
          </div>
        </AdaptiveCard>

        {/* Section 2: Long-text overflow check + GateStepper */}
        <AdaptiveCard data-testid="long-text-card">
          <div class="flex items-center justify-between gap-2 min-w-0">
            <Text truncate class="font-semibold">
              1ZTI8TUUYR-PELANGGAN-SUPER-PANJANG-TANPA-SPASI-UNTUK-UJI-OVERFLOW-DI-VIEWPORT-360PX-SEWERP
            </Text>
            <StatusBadge domain="qc" status="rework" />
          </div>
        </AdaptiveCard>

        <GateStepper />

        {/* Section 3: Inputs & Steppers */}
        <AdaptiveCard header={<Heading level={2}>Inputs & Steppers</Heading>}>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <TextInput
              label="Password"
              type="password"
              value={pwd()}
              error={pwdErr()}
              onInput={(e) => {
                setPwd(e.currentTarget.value);
                setPwdErr(
                  e.currentTarget.value.length > 0 && e.currentTarget.value.length < 6
                    ? 'Minimal 6 karakter'
                    : undefined
                );
              }}
            />
            <Select
              label="Tahap Produksi"
              placeholder="Pilih tahap"
              value={selectVal()}
              onChange={(e) => setSelectVal(e.currentTarget.value)}
              options={[
                { value: 'cutting', label: 'Potong' },
                { value: 'sewing', label: 'Jahit' },
              ]}
            />
            <SearchInput
              value={searchQ()}
              placeholder="Cari order..."
              onSearch={(q) => {
                setSearchQ(q);
                setSearchApplied(q);
              }}
            />
            <div class="text-xs text-[#5F6F62]" data-testid="search-applied">
              Query: {searchApplied()}
            </div>
            <NumberStepper value={qty()} min={0} max={5} presets={[1, 5, 10]} onChange={setQty} />
            <Textarea
              label="Catatan"
              maxLength={100}
              value={notes()}
              onInput={(e) => setNotes(e.currentTarget.value)}
            />
            <Checkbox label="Setuju syarat produksi" checked={checked()} onChange={setChecked} />
            <RadioGroup
              name="filter"
              variant="pill"
              value={radioVal()}
              onChange={setRadioVal}
              options={[
                { value: 'all', label: 'Semua' },
                { value: 'urgent', label: 'Mendesak' },
              ]}
            />
          </div>
        </AdaptiveCard>

        {/* Section 4: Tabs, Dropdown, Modal, Scanner, FileCapture */}
        <AdaptiveCard header={<Heading level={2}>Tabs, Dropdown, Modal & Scanner</Heading>}>
          <div class="space-y-4">
            <Tabs value={tabVal()} onChange={setTabVal}>
              <TabList>
                <Tab value="semua" count={3}>
                  Semua
                </Tab>
                <Tab value="dp" count={1}>
                  Menunggu DP
                </Tab>
                <Tab value="disabled" disabled>
                  Nonaktif
                </Tab>
              </TabList>
              <TabPanel value="semua" class="pt-2 text-sm">
                Panel Semua Pesanan
              </TabPanel>
              <TabPanel value="dp" class="pt-2 text-sm">
                Panel Menunggu DP
              </TabPanel>
            </Tabs>

            <div class="flex flex-wrap items-center gap-2">
              <Button data-testid="open-modal-btn" variant="primary" size="floor" onClick={() => setModalOpen(true)}>
                Buka Modal
              </Button>
              <Button
                data-testid="open-scanner-btn"
                variant="outline"
                size="floor"
                onClick={() => setScannerOpen(true)}
              >
                Scan SPK
              </Button>
              <Dropdown>
                <DropdownTrigger class="h-10 px-3 rounded-xl border border-matcha-200 bg-white text-sm gap-1">
                  <MoreVertical class="w-4 h-4" />
                  <span>Aksi</span>
                </DropdownTrigger>
                <DropdownMenu align="end">
                  <DropdownItem icon={<CheckCircle2 class="w-4 h-4" />} onSelect={() => setDropdownAction('verified')}>
                    Verifikasi
                  </DropdownItem>
                  <DropdownItem
                    tone="danger"
                    icon={<Trash2 class="w-4 h-4" />}
                    onSelect={() => setDropdownAction('deleted')}
                  >
                    Hapus
                  </DropdownItem>
                </DropdownMenu>
              </Dropdown>
              <span data-testid="dropdown-result" class="text-xs font-mono">
                {dropdownAction()}
              </span>
              <span data-testid="scanned-code" class="text-xs font-mono">
                {scannedCode()}
              </span>
            </div>

            <FileCaptureInput onCapture={() => toast.info('Foto siap diupload')} />
          </div>
        </AdaptiveCard>

        {/* Section 5: Calendar & Time */}
        <AdaptiveCard header={<Heading level={2}>Calendar & Time</Heading>}>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <DatePicker label="Tenggat Produksi" value={pickedDate()} minDate={minH3} onChange={setPickedDate} />
            <DateRangePicker value={range()} onChange={setRange} />
            <TimePicker label="Jam Shift" value={timeVal()} onChange={setTimeVal} />
            <DateTimePicker date={dtVal().date} time={dtVal().time} onChange={setDtVal} />
          </div>
        </AdaptiveCard>

        {/* Section 6: DataTable & Feedback */}
        <AdaptiveCard
          header={<Heading level={2}>Configurable DataTable & Skeleton</Heading>}
          actions={
            <div class="flex flex-wrap items-center gap-2">
              <Button
                size="sm"
                variant={tableLoading() ? 'secondary' : 'outline'}
                onClick={() => setTableLoading((v) => !v)}
              >
                {tableLoading() ? 'Stop Skeleton' : 'Simulasi Loading'}
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={() =>
                  setTableDensity((d) =>
                    d === 'comfortable' ? 'compact' : d === 'compact' ? 'spacious' : 'comfortable'
                  )
                }
              >
                Density: {tableDensity()}
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={() => setSidebarMode((m) => (m === 'rail' ? 'hidden' : 'rail'))}
              >
                Sidebar: {sidebarMode()}
              </Button>
            </div>
          }
        >
          <DataTable
            data={tableRows()}
            columns={columns}
            loading={tableLoading()}
            density={tableDensity()}
            searchable
            columnToggle
            selectable
            expandable
            striped
            pagination={{
              page: page(),
              pageSize: tablePageSize(),
              pageSizeOptions: [10, 20, 50, 100],
              totalItems: ALL_DEMO_ORDERS.length,
              showPageNumbers: true,
              onPageChange: fetchTablePage,
              onPageSizeChange: (nextSize) => fetchTablePage(1, nextSize),
            }}
            renderExpandedRow={(row) => (
              <div class="text-xs text-[#435246] flex flex-wrap items-center gap-4">
                <span>
                  Pelanggan: <strong>{row.customer}</strong>
                </span>
                <span>
                  Order: <MonoCode code={row.orderNumber} />
                </span>
                <span>
                  Total: <CurrencyText amount={row.total} />
                </span>
              </div>
            )}
            renderMobileCard={(row) => (
              <AdaptiveCard class="mobile-order-card">
                <div class="flex items-center justify-between gap-2">
                  <MonoCode code={row.orderNumber} />
                  <StatusBadge domain="order" status={row.status} />
                </div>
                <div class="mt-2 flex items-center justify-between text-sm">
                  <span class="truncate">{row.customer}</span>
                  <CurrencyText amount={row.total} />
                </div>
              </AdaptiveCard>
            )}
          />
        </AdaptiveCard>

        {/* Section 6B: Infinite Scroll View */}
        <AdaptiveCard
          header={<Heading level={2}>Infinite Scroll View & Skeleton</Heading>}
          actions={
            <div class="flex flex-wrap items-center gap-2">
              <Button
                size="sm"
                variant={infLoading() ? 'secondary' : 'outline'}
                onClick={() => {
                  setInfLoading(true);
                  setInfItems([]);
                  setInfHasMore(true);
                  setTimeout(() => {
                    setInfItems(DEMO_ORDERS);
                    setInfLoading(false);
                  }, 1200);
                }}
              >
                Simulasi Initial Load
              </Button>
              <Button size="sm" variant="outline" onClick={() => setInfLayout((l) => (l === 'grid' ? 'list' : 'grid'))}>
                Layout: {infLayout()}
              </Button>
            </div>
          }
        >
          <InfiniteScrollView
            items={infItems()}
            layout={infLayout()}
            maxHeight="340px"
            loading={infLoading()}
            loadingMore={infLoadingMore()}
            hasMore={infHasMore()}
            showManualTrigger
            onLoadMore={() => {
              if (infLoadingMore() || !infHasMore()) return;
              setInfLoadingMore(true);
              setTimeout(() => {
                const currentLen = infItems().length;
                const nextBatch: DemoOrder[] = DEMO_ORDERS.map((o, i) => ({
                  ...o,
                  id: `${currentLen + i + 1}`,
                  orderNumber: `${o.orderNumber.slice(0, 8)}${currentLen + i + 1}`,
                }));
                setInfItems((prev) => [...prev, ...nextBatch]);
                if (currentLen + nextBatch.length >= 9) setInfHasMore(false);
                setInfLoadingMore(false);
              }, 900);
            }}
            renderItem={(row) => (
              <AdaptiveCard>
                <div class="flex items-center justify-between gap-2">
                  <MonoCode code={row.orderNumber} />
                  <StatusBadge domain="order" status={row.status} />
                </div>
                <div class="mt-2 flex items-center justify-between text-sm">
                  <span class="truncate font-medium">{row.customer}</span>
                  <CurrencyText amount={row.total} />
                </div>
              </AdaptiveCard>
            )}
          />
        </AdaptiveCard>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <ShimmerSkeleton variant="card" count={2} />
          <EmptyState
            icon={<Package class="w-6 h-6" />}
            title="Belum Ada Pesanan"
            description="Buat pesanan pertama Anda."
            actionLabel="Buat Pesanan"
            onAction={() => toast.info('Navigasi ke form pesanan')}
          />
        </div>

        {/* Section 7: Charts (Fluent SolidJS) */}
        <div class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <Heading level={2}>Charts (Fluent SolidJS)</Heading>
            <Sparkline data={[12, 18, 15, 24, 29, 34]} valueText="+28%" />
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <LineChart
              data={{
                chartTitle: 'Omzet Bulanan (Juta Rp)',
                lineChartData: [
                  {
                    legend: 'Omzet',
                    data: [
                      { x: 'Jul', y: 85 },
                      { x: 'Agu', y: 98 },
                      { x: 'Sep', y: 112 },
                      { x: 'Okt', y: 124 },
                      { x: 'Nov', y: 142 },
                    ],
                  },
                ],
              }}
            />
            <DonutChart
              valueInsideDonut="18"
              data={{
                chartTitle: 'Status Pesanan Aktif',
                chartData: [
                  { legend: 'Produksi', data: 8, color: '#3F6F34' },
                  { legend: 'Menunggu DP', data: 4, color: '#D97706' },
                  { legend: 'QC', data: 3, color: '#7C3AED' },
                  { legend: 'Siap Kirim', data: 3, color: '#0D9488' },
                ],
              }}
            />
            <VerticalBarChart
              chartTitle="Output per Tahap (Pcs)"
              data={[
                { x: 'Potong', y: 320, legend: 'Potong' },
                { x: 'Jahit', y: 260, legend: 'Jahit' },
                { x: 'Sablon', y: 190, legend: 'Sablon' },
                { x: 'Finishing', y: 150, legend: 'Finishing' },
              ]}
            />
            <GaugeChart
              chartTitle="Kapasitas Produksi"
              chartValue={78}
              sublabel="%"
              segments={[
                { legend: 'Aman', size: 60, color: '#3F6F34' },
                { legend: 'Padat', size: 25, color: '#D97706' },
                { legend: 'Overload', size: 15, color: '#D9537C' },
              ]}
            />
            <AreaChart
              mode="stacked"
              data={{
                chartTitle: 'Arus Kas Mingguan',
                lineChartData: [
                  {
                    legend: 'DP Masuk',
                    data: [
                      { x: 'M1', y: 20 },
                      { x: 'M2', y: 35 },
                      { x: 'M3', y: 28 },
                      { x: 'M4', y: 42 },
                    ],
                  },
                  {
                    legend: 'Pelunasan',
                    data: [
                      { x: 'M1', y: 15 },
                      { x: 'M2', y: 25 },
                      { x: 'M3', y: 30 },
                      { x: 'M4', y: 38 },
                    ],
                  },
                ],
              }}
            />
            <HorizontalBarChart
              data={[
                {
                  chartTitle: 'Target Pengiriman Bulan Ini',
                  chartData: [{ legend: 'Terkirim', horizontalBarChartdata: { x: 42, y: 60 } }],
                },
                {
                  chartTitle: 'Lolos Cek Pertama',
                  chartData: [{ legend: 'Lolos', horizontalBarChartdata: { x: 88, y: 100 }, color: '#059669' }],
                },
              ]}
            />
            <GroupedVerticalBarChart
              chartTitle="Jahit vs QC Lolos"
              data={[
                {
                  name: 'Kaos',
                  series: [
                    { key: 'jahit', legend: 'Jahit', data: 120 },
                    { key: 'qc', legend: 'QC Lolos', data: 115 },
                  ],
                },
                {
                  name: 'Polo',
                  series: [
                    { key: 'jahit', legend: 'Jahit', data: 80 },
                    { key: 'qc', legend: 'QC Lolos', data: 76 },
                  ],
                },
              ]}
            />
            <VerticalStackedBarChart
              chartTitle="Komposisi Produksi & Target"
              data={[
                {
                  xAxisPoint: 'Line A',
                  chartData: [
                    { legend: 'Selesai', data: 50 },
                    { legend: 'Jahit Ulang', data: 8, color: '#D9537C' },
                  ],
                  lineData: { y: 60, legend: 'Target' },
                },
                {
                  xAxisPoint: 'Line B',
                  chartData: [
                    { legend: 'Selesai', data: 42 },
                    { legend: 'Jahit Ulang', data: 5, color: '#D9537C' },
                  ],
                  lineData: { y: 55, legend: 'Target' },
                },
              ]}
            />
          </div>
        </div>
      </div>

      <FloatingActionBar>
        <Button variant="outline" size="floor" class="flex-1">
          Kirim WA
        </Button>
        <Button variant="primary" size="floor" class="flex-1">
          + Catat Bayar
        </Button>
      </FloatingActionBar>

      <AdaptiveSheetModal isOpen={modalOpen()} onClose={() => setModalOpen(false)} title="Tambah Pelanggan">
        <ModalBody class="p-0 space-y-3">
          <Text>Contoh modal adaptif dengan DatePicker bersarang.</Text>
          <DatePicker label="Tanggal Lahir / Target" value={pickedDate()} onChange={setPickedDate} />
          <Button
            data-testid="modal-toast-btn"
            variant="secondary"
            onClick={() => toast.success('Toast di atas modal')}
          >
            Tampilkan Toast
          </Button>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 mt-4">
          <Button variant="outline" onClick={() => setModalOpen(false)}>
            Batal
          </Button>
          <Button variant="primary" onClick={() => setModalOpen(false)}>
            Simpan
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      <CameraBarcodeScannerModal
        isOpen={scannerOpen()}
        onClose={() => setScannerOpen(false)}
        onScan={(code) => {
          setScannedCode(code);
          setScannerOpen(false);
        }}
      />
    </AppShell>
  );
}
