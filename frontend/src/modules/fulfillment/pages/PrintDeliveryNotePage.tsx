import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createShipmentDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';

export function PrintDeliveryNotePage() {
  const params = useParams();
  const shipmentQuery = createShipmentDetailQuery(() => params.id);

  return (
    <PrintLayout
      title="SURAT JALAN PENGIRIMAN"
      documentNumber={`SJ-${params.id.slice(0, 8).toUpperCase()}`}
      date={shipmentQuery.data?.shipped_at || new Date().toISOString()}
    >
      <Show
        when={shipmentQuery.data}
        fallback={<div class="text-sm text-slate-500 p-4">Memuat data surat jalan...</div>}
      >
        {(ship) => (
          <div class="space-y-6 text-sm">
            <div class="p-4 border border-slate-300 rounded-lg grid grid-cols-2 gap-4">
              <div>
                <span class="text-xs text-slate-500 block">Penerima Paket:</span>
                <strong class="text-base text-slate-900">{ship().recipient_name}</strong>
                <p class="text-xs text-slate-600 mt-1">
                  {ship().recipient_address || ship().destination}
                  {ship().recipient_phone ? ` (Telp: ${ship().recipient_phone})` : ''}
                </p>
              </div>
              <div class="text-right">
                <span class="text-xs text-slate-500 block">Ekspedisi / Layanan:</span>
                <strong class="text-base text-slate-900">
                  {ship().courier_name || ship().delivery_method}
                  {ship().service_name ? ` — ${ship().service_name}` : ''}
                </strong>
                <p class="text-xs font-mono font-bold text-indigo-700 mt-1">
                  No. Resi: {ship().tracking_number || '-'}
                </p>
                <p class="text-xs text-slate-500 mt-0.5">Order: #{ship().order_number}</p>
              </div>
            </div>

            {/* Packing Item Table */}
            <table class="w-full text-left border-collapse border border-slate-400 mt-4">
              <thead>
                <tr class="bg-slate-200 text-xs font-bold uppercase">
                  <th class="border border-slate-400 p-2.5">No</th>
                  <th class="border border-slate-400 p-2.5">Kode Koli &amp; Isi Paket</th>
                  <th class="border border-slate-400 p-2.5 text-center">Kuantiti</th>
                  <th class="border border-slate-400 p-2.5">Berat &amp; Dimensi</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={ship().packages ?? []}
                  fallback={
                    <tr>
                      <td class="border border-slate-400 p-2.5">1</td>
                      <td class="border border-slate-400 p-2.5 font-bold">Paket Order #{ship().order_number}</td>
                      <td class="border border-slate-400 p-2.5 text-center font-bold">1 Koli</td>
                      <td class="border border-slate-400 p-2.5 text-xs text-slate-600">-</td>
                    </tr>
                  }
                >
                  {(pkg, idx) => (
                    <tr>
                      <td class="border border-slate-400 p-2.5">{idx() + 1}</td>
                      <td class="border border-slate-400 p-2.5">
                        <div class="font-bold">{pkg.package_code || `KOLI-${pkg.package_number}`}</div>
                        <div class="text-xs text-slate-700">{pkg.contents_summary}</div>
                      </td>
                      <td class="border border-slate-400 p-2.5 text-center font-bold">{pkg.quantity} Pcs</td>
                      <td class="border border-slate-400 p-2.5 text-xs text-slate-600">
                        {(pkg.weight_grams / 1000).toFixed(1)} kg
                        {pkg.dimensions_cm ? ` • ${pkg.dimensions_cm} cm` : ''}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>

            {/* 3 Rangkap Signatures */}
            <div class="grid grid-cols-3 gap-6 pt-12 text-center text-xs">
              <div>
                <p class="font-semibold mb-16">Pengirim (Gudang Bengkel)</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-16">Sopir / Kurir Ekspedisi</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-16">Penerima Barang</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
            </div>

            <div class="text-[10px] text-slate-500 italic pt-6 border-t border-slate-200 text-center">
              Lembar 1: Asli untuk Pelanggan &bull; Lembar 2: Arsip Bengkel &bull; Lembar 3: Ekspedisi / Kurir
            </div>
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
