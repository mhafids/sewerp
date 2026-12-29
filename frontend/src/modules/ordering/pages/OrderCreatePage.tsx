import { createSignal, createResource, For } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { orderFormStore } from '../stores/order-form.store';
import { customerService } from '@/modules/crm/services/customer.service';
import { orderService } from '../services/order.service';
import { SizeMatrixGrid } from '../components/SizeMatrixGrid';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { CustomerModal } from '@/modules/crm/components/CustomerModal';
import { useToast } from '@/shared/hooks/useToast';
import { formatRupiah } from '@/shared/utils/currency';
import { Plus, Trash2, ArrowLeft, UserPlus } from '@/shared/components/icons';
import { problemMessage } from '@/shared/APIs/types';

export function OrderCreatePage() {
  const navigate = useNavigate();
  const toast = useToast();
  const [isCustomerModalOpen, setIsCustomerModalOpen] = createSignal(false);
  const [loading, setLoading] = createSignal(false);

  const [customers, { refetch: refetchCustomers }] = createResource(async () => {
    return customerService.lookupCustomers('');
  });

  const handleCreateOrder = async (e: Event) => {
    e.preventDefault();
    if (!orderFormStore.state.customerId) {
      toast.error('Gagal', 'Pilih pelanggan terlebih dahulu.');
      return;
    }

    setLoading(true);
    try {
      const payload = {
        customer: { id: orderFormStore.state.customerId },
        schedule: { deadline: orderFormStore.state.deadline },
        financials: {
          shipping_fee: orderFormStore.state.shippingFee,
          discount_amount: orderFormStore.state.discountAmount,
        },
        specifications: {
          notes: orderFormStore.state.notes,
        },
        items: orderFormStore.state.items.map((it, idx) => ({
          product_type: it.product_type,
          fabric_type: it.fabric_type,
          fabric_color: it.fabric_color,
          embellishment_type: it.embellishment_type,
          sizing: {
            breakdown: it.size_quantities,
            total_quantity: orderFormStore.getItemTotalQty(idx),
          },
          pricing: {
            unit_price: it.unit_price,
          },
          notes: it.notes,
        })),
      };

      const res = await orderService.createOrder(payload);
      toast.success('Pesanan Dibuat', `Pesanan #${res.order_number} berhasil dibuat.`);
      orderFormStore.reset();
      navigate(`/orders/${res.id}`);
    } catch (err) {
      toast.error('Gagal', problemMessage(err, 'Gagal menyimpan pesanan.'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div class="max-w-6xl mx-auto p-4 sm:p-6 space-y-6">
      <div class="flex items-center gap-3">
        <a href="/orders" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg transition">
          <ArrowLeft class="w-5 h-5" />
        </a>
        <div>
          <h1 class="text-2xl font-bold text-slate-900">Formulir Pesanan Baru</h1>
          <p class="text-sm text-slate-500">Pecah kuantiti per matriks ukuran pakaian dan hitung otomatis biaya</p>
        </div>
      </div>

      <form onSubmit={handleCreateOrder} class="space-y-6">
        {/* Informasi Utama */}
        <div class="bg-white p-6 rounded-2xl border border-slate-200/90 shadow-sm space-y-4">
          <h2 class="text-base font-semibold text-slate-900 border-b border-slate-100 pb-3">
            Informasi Pelanggan & Jadwal
          </h2>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div class="sm:col-span-2">
              <label class="text-sm font-medium text-slate-700 block mb-1.5">Pilih Pelanggan *</label>
              <div class="flex gap-2">
                <select
                  class="flex-1 h-10 px-3 text-sm bg-white border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-100 focus:border-indigo-600"
                  value={orderFormStore.state.customerId}
                  onChange={(e) => orderFormStore.setCustomerId(e.currentTarget.value)}
                  required
                >
                  <option value="">-- Pilih Pelanggan Terdaftar --</option>
                  <For each={customers()}>
                    {(c) => (
                      <option value={c.id}>
                        {c.name} ({c.phone || 'No phone'})
                      </option>
                    )}
                  </For>
                </select>
                <Button variant="secondary" type="button" onClick={() => setIsCustomerModalOpen(true)}>
                  <UserPlus class="w-4 h-4 mr-1" />
                  Baru
                </Button>
              </div>
            </div>

            <Input
              label="Target Tenggat *"
              type="date"
              value={orderFormStore.state.deadline}
              onInput={(e) => orderFormStore.setDeadline(e.currentTarget.value)}
              required
            />
          </div>

          <Input
            label="Catatan Khusus Pesanan"
            placeholder="Packing plastik satuan, label hangtag brand dipasang di leher belakang"
            value={orderFormStore.state.notes}
            onInput={(e) => orderFormStore.setNotes(e.currentTarget.value)}
          />
        </div>

        {/* Item-Item Pesanan */}
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-bold text-slate-900">Daftar Produk Pakaian</h2>
            <Button variant="secondary" size="sm" type="button" onClick={orderFormStore.addItem}>
              <Plus class="w-4 h-4 mr-1" />
              Tambah Item Lain
            </Button>
          </div>

          <For each={orderFormStore.state.items}>
            {(item, idx) => (
              <div class="bg-white p-6 rounded-2xl border border-slate-200/90 shadow-sm space-y-5 relative">
                <div class="flex items-center justify-between border-b border-slate-100 pb-3">
                  <span class="text-sm font-bold text-indigo-700">
                    ITEM #{idx() + 1}: {item.product_type}
                  </span>
                  {orderFormStore.state.items.length > 1 && (
                    <button
                      type="button"
                      onClick={() => orderFormStore.removeItem(idx())}
                      class="text-rose-600 hover:text-rose-800 text-xs font-semibold flex items-center gap-1 p-1"
                    >
                      <Trash2 class="w-4 h-4" /> Hapus Item
                    </button>
                  )}
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-4 gap-4">
                  <Input
                    label="Nama Produk *"
                    placeholder="Kaos Polo Bordir Lacoste"
                    value={item.product_type}
                    onInput={(e) => orderFormStore.updateItem(idx(), 'product_type', e.currentTarget.value)}
                    required
                  />
                  <Input
                    label="Jenis Kain *"
                    placeholder="Lacoste CVC 24s"
                    value={item.fabric_type}
                    onInput={(e) => orderFormStore.updateItem(idx(), 'fabric_type', e.currentTarget.value)}
                    required
                  />
                  <Input
                    label="Warna Bahan *"
                    placeholder="Navy Blue"
                    value={item.fabric_color}
                    onInput={(e) => orderFormStore.updateItem(idx(), 'fabric_color', e.currentTarget.value)}
                    required
                  />
                  <Input
                    label="Harga Satuan (Rp) *"
                    type="number"
                    min="1000"
                    value={item.unit_price}
                    onInput={(e) => orderFormStore.updateItem(idx(), 'unit_price', parseInt(e.currentTarget.value, 10))}
                    required
                  />
                </div>

                {/* Size Matrix Grid */}
                <SizeMatrixGrid itemIndex={idx()} />
              </div>
            )}
          </For>
        </div>

        {/* Ringkasan Biaya & Submit */}
        <div class="bg-white p-6 rounded-2xl border border-slate-200/90 shadow-sm space-y-4">
          <h2 class="text-base font-semibold text-slate-900 border-b border-slate-100 pb-3">
            Ringkasan Biaya & Gerbang Pembayaran
          </h2>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Input
              label="Ongkos Kirim (Rp)"
              type="number"
              min="0"
              value={orderFormStore.state.shippingFee}
              onInput={(e) => orderFormStore.setShippingFee(parseInt(e.currentTarget.value, 10) || 0)}
            />
            <Input
              label="Potongan Diskon (Rp)"
              type="number"
              min="0"
              value={orderFormStore.state.discountAmount}
              onInput={(e) => orderFormStore.setDiscountAmount(parseInt(e.currentTarget.value, 10) || 0)}
            />
          </div>

          <div class="pt-4 border-t border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div>
              <div class="text-sm text-slate-500">Total Nilai Pesanan:</div>
              <div class="text-2xl font-bold font-mono text-slate-900">
                {formatRupiah(orderFormStore.getGrandTotal())}
              </div>
              <div class="text-xs font-semibold text-amber-700 mt-1">
                Target Uang Muka (DP 50%): {formatRupiah(orderFormStore.getDpTargetAmount())}
              </div>
            </div>

            <Button type="submit" size="floor" loading={loading()}>
              Konfirmasi & Buat Pesanan
            </Button>
          </div>
        </div>
      </form>

      <CustomerModal
        isOpen={isCustomerModalOpen()}
        onClose={() => setIsCustomerModalOpen(false)}
        onSuccess={(id) => {
          refetchCustomers();
          if (id) orderFormStore.setCustomerId(id);
        }}
      />
    </div>
  );
}
