import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createShipmentDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { PrintFooterNote, PrintLetterhead } from '@/shared/components/print/PrintLetterhead';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintDeliveryNotePage() {
  const params = useParams<{ id: string }>();
  const shipmentQuery = createShipmentDetailQuery(() => params.id);

  return (
    <PrintLayout title="SURAT JALAN PENGIRIMAN">
      <Show
        when={shipmentQuery.data}
        fallback={<div class="text-sm text-slate-500 p-4">Memuat data surat jalan...</div>}
      >
        {(ship) => (
          <div class="space-y-6 thermal:space-y-2">
            <PrintLetterhead />
            <div class="flex justify-between items-start gap-4 border-b border-slate-300 pb-3 thermal:block thermal:pb-2">
              <div>
                <div class="font-bold text-base thermal:text-sm">SURAT JALAN PENGIRIMAN</div>
                <div class="text-xs text-slate-500 thermal:text-[9px]">
                  No. SJ-{params.id.slice(0, 8).toUpperCase()} •{' '}
                  {formatDateIndo(ship().shipped_at || new Date().toISOString())}
                </div>
              </div>
              <div class="text-right thermal:text-left thermal:mt-1">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Order</div>
                <div class="font-mono font-bold uppercase thermal:text-sm">#{ship().order_number}</div>
              </div>
            </div>

            <div class="p-4 border border-slate-300 rounded-lg grid grid-cols-2 gap-4 thermal:grid-cols-1 thermal:gap-2 thermal:rounded-none thermal:p-2">
              <div>
                <span class="text-xs text-slate-500 block thermal:text-[9px]">Penerima Paket</span>
                <strong class="text-base text-slate-900 thermal:text-sm">{ship().recipient_name}</strong>
                <p class="text-xs text-slate-600 mt-1 thermal:text-[9px] thermal:mt-0">
                  {ship().recipient_address || ship().destination}
                  {ship().recipient_phone ? ` (Telp: ${ship().recipient_phone})` : ''}
                </p>
              </div>
              <div class="text-right thermal:text-left">
                <span class="text-xs text-slate-500 block thermal:text-[9px]">
                  Ekspedisi / Layanan
                </span>
                <strong class="text-base text-slate-900 thermal:text-sm">
                  {ship().courier_name || ship().delivery_method}
                  {ship().service_name ? ` — ${ship().service_name}` : ''}
                </strong>
                <p class="text-xs font-mono font-bold text-indigo-700 mt-1 thermal:mt-0">
                  No. Resi: {ship().tracking_number || '-'}
                </p>
              </div>
            </div>

            {/* Packing Item Table */}
            <table class="w-full text-left border-collapse border border-slate-400 thermal:text-[8px] thermal:leading-tight">
              <thead>
                <tr class="bg-slate-200 text-xs font-bold uppercase thermal:text-[8px]">
                  <th class="border border-slate-400 p-2.5 thermal:p-1">No</th>
                  <th class="border border-slate-400 p-2.5 thermal:p-1">Kode Koli &amp; Isi Paket</th>
                  <th class="border border-slate-400 p-2.5 text-center thermal:p-1">Kuantiti</th>
                  <th class="border border-slate-400 p-2.5 thermal:p-1">Berat &amp; Dimensi</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={ship().packages ?? []}
                  fallback={
                    <tr>
                      <td class="border border-slate-400 p-2.5 thermal:p-1">1</td>
                      <td class="border border-slate-400 p-2.5 font-bold thermal:p-1">
                        Paket Order #{ship().order_number}
                      </td>
                      <td class="border border-slate-400 p-2.5 text-center font-bold thermal:p-1">
                        1 Koli
                      </td>
                      <td class="border border-slate-400 p-2.5 text-xs text-slate-600 thermal:p-1">-</td>
                    </tr>
                  }
                >
                  {(pkg, idx) => (
                    <tr>
                      <td class="border border-slate-400 p-2.5 thermal:p-1">{idx() + 1}</td>
                      <td class="border border-slate-400 p-2.5 thermal:p-1">
                        <div class="font-bold">{pkg.package_code || `KOLI-${pkg.package_number}`}</div>
                        <div class="text-xs text-slate-700 thermal:text-[8px]">
                          {pkg.contents_summary}
                        </div>
                      </td>
                      <td class="border border-slate-400 p-2.5 text-center font-bold thermal:p-1">
                        {pkg.quantity} Pcs
                      </td>
                      <td class="border border-slate-400 p-2.5 text-xs text-slate-600 thermal:p-1">
                        {(pkg.weight_grams / 1000).toFixed(1)} kg
                        {pkg.dimensions_cm ? ` • ${pkg.dimensions_cm} cm` : ''}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>

            {/* 3 Rangkap Signatures */}
            <div class="grid grid-cols-3 gap-6 pt-8 text-center text-xs thermal:grid-cols-1 thermal:gap-3 thermal:pt-2">
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Pengirim (Gudang Bengkel)</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Sopir / Kurir Ekspedisi</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Penerima Barang</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
            </div>

            <div class="text-[10px] text-slate-500 italic pt-4 border-t border-slate-200 text-center thermal:text-[8px] thermal:pt-2">
              Lembar 1: Asli untuk Pelanggan • Lembar 2: Arsip Bengkel • Lembar 3: Ekspedisi / Kurir
            </div>
            <PrintFooterNote class="mt-2 text-[10px] text-slate-500 text-center thermal:text-[8px]" />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
