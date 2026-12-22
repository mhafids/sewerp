/**
 * Profil perusahaan untuk dokumen cetak (label kurir, nota, dsb).
 * Ganti nilai di bawah dengan data perusahaan yang sebenarnya.
 */
export interface CompanyProfile {
  name: string;
  street: string;
  city: string;
  province: string;
  postal_code: string;
  phone: string;
}

export const COMPANY_PROFILE: CompanyProfile = {
  name: 'SewERP Konveksi Indonesia',
  street: 'Jl. Contoh Alamat No. 10', // TODO: ganti dengan alamat asli
  city: 'Bandung',
  province: 'Jawa Barat',
  postal_code: '40111', // TODO: ganti dengan kode pos asli
  phone: '0812-0000-0000', // TODO: ganti dengan no. telp asli
};
