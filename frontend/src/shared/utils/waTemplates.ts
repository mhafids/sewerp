import { formatRupiah } from './currency';
import { formatDateIndo } from './date';

export interface WaBillingParams {
  orderNumber: string;
  customerName: string;
  totalAmount: number;
  paidAmount: number;
  deadline: string;
  bankName?: string;
  accountNumber?: string;
  accountHolder?: string;
}

export function generateWaBillingText(params: WaBillingParams): string {
  const remaining = Math.max(0, params.totalAmount - params.paidAmount);
  const isDpPaid = params.paidAmount > 0;
  const dpAmount = Math.round(params.totalAmount * 0.5);

  let text = `*TAGIHAN PESANAN SewERP*\n`;
  text += `----------------------------------------\n`;
  text += `Halo Kak *${params.customerName}*,\n`;
  text += `Berikut rincian tagihan untuk pesanan *#${params.orderNumber}*:\n\n`;
  text += `• Total Pesanan : *${formatRupiah(params.totalAmount)}*\n`;
  text += `• Sudah Dibayar : *${formatRupiah(params.paidAmount)}*\n`;
  text += `• Sisa Tagihan  : *${formatRupiah(remaining)}*\n`;
  text += `• Target Selesai: *${formatDateIndo(params.deadline)}*\n\n`;

  if (!isDpPaid) {
    text += `Silakan melakukan pembayaran DP minimal 50% (*${formatRupiah(dpAmount)}*) agar pesanan dapat segera diproses ke lantai produksi.\n\n`;
  } else if (remaining > 0) {
    text += `Pesanan telah siap / selesai QC. Mohon melakukan pelunasan sisa tagihan agar pesanan dapat segera kami kirim.\n\n`;
  }

  text += `*Rekening Pembayaran:*\n`;
  text += `• Bank : ${params.bankName || 'BCA'}\n`;
  text += `• No. Rek : *${params.accountNumber || '123-456-7890'}*\n`;
  text += `• A.N. : ${params.accountHolder || 'Konveksi SewERP'}\n\n`;
  text += `Harap kirimkan bukti transfer setelah pembayaran berhasil. Terima kasih! 🙏`;

  return text;
}
