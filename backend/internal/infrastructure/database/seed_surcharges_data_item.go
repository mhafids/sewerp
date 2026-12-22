package database

import srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"

// surchargeSeedItem mengelompokkan kasus per_item: biaya fitur, setup, dan
// desain yang dikenakan flat sekali per baris item model.
var surchargeSeedItem = []surchargeSeed{
	{Name: "Lengan Panjang", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Tambahan bahan & jahitan konversi lengan pendek ke panjang per model.", Status: srgentities.StatusActive},
	{Name: "Lengan 3/4", Scope: srgentities.ScopePerItem, Amount: 10000, Description: "Konversi potongan lengan tiga per empat per model.", Status: srgentities.StatusActive},
	{Name: "Lengan Reglan", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Pola lengan reglan menyambung leher per model.", Status: srgentities.StatusActive},
	{Name: "Hoodie Berhood", Scope: srgentities.ScopePerItem, Amount: 18000, Description: "Tambahan pola hood, tali serut, dan eyelet per model hoodie.", Status: srgentities.StatusActive},
	{Name: "Kerah Wangki Polo", Scope: srgentities.ScopePerItem, Amount: 18000, Description: "Kerah rajut wangki plus plaket kancing per model polo.", Status: srgentities.StatusActive},
	{Name: "Kerah Shanghai", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Kerah shanghai berdiri dengan interlining per model.", Status: srgentities.StatusActive},
	{Name: "Saku Dada", Scope: srgentities.ScopePerItem, Amount: 5000, Description: "Tambahan saku dada standar per model.", Status: srgentities.StatusActive},
	{Name: "Saku Samping Celana", Scope: srgentities.ScopePerItem, Amount: 8000, Description: "Tambahan konstruksi saku samping per model celana.", Status: srgentities.StatusActive},
	{Name: "Saku Zipper Aman", Scope: srgentities.ScopePerItem, Amount: 10000, Description: "Saku dengan resleting tersembunyi per model.", Status: srgentities.StatusActive},
	{Name: "Resleting Depan Full Zipper", Scope: srgentities.ScopePerItem, Amount: 15000, Description: "Resleting logam/YKK sepanjang depan jaket per model.", Status: srgentities.StatusActive},
	{Name: "Resleting Saku Depan", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Resleting tersembunyi di saku depan per model.", Status: srgentities.StatusActive},
	{Name: "Kantong Kanguru", Scope: srgentities.ScopePerItem, Amount: 10000, Description: "Saku depan menyilang khas hoodie per model.", Status: srgentities.StatusActive},
	{Name: "Tali Serut Drawstring", Scope: srgentities.ScopePerItem, Amount: 8000, Description: "Tali flat dengan stopper untuk bagian bawah/hood per model.", Status: srgentities.StatusActive},
	{Name: "Manset Rib", Scope: srgentities.ScopePerItem, Amount: 9000, Description: "Manset rib 2x1 di ujung lengan per model.", Status: srgentities.StatusActive},
	{Name: "Bawah Rib", Scope: srgentities.ScopePerItem, Amount: 9000, Description: "Bawah rib elastis khas sweater/hoodie per model.", Status: srgentities.StatusActive},
	{Name: "Panel Colorblock", Scope: srgentities.ScopePerItem, Amount: 14000, Description: "Kombinasi 2-3 warna kain dalam satu model per baris item.", Status: srgentities.StatusActive},
	{Name: "Jahitan Flatlock", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Jahitan datar anti-gatal khas jersey olahraga per model.", Status: srgentities.StatusActive},
	{Name: "Jahitan Double Stitch", Scope: srgentities.ScopePerItem, Amount: 8000, Description: "Rendaan ganda untuk kekuatan jahitan per model.", Status: srgentities.StatusActive},
	{Name: "Jahitan Rantai Ekspor", Scope: srgentities.ScopePerItem, Amount: 10000, Description: "Chain stitch standar ekspor di bagian bawah per model.", Status: srgentities.StatusActive},
	{Name: "Yokes Belakang", Scope: srgentities.ScopePerItem, Amount: 8000, Description: "Potongan yokes di punggung kemeja per model.", Status: srgentities.StatusActive},
	{Name: "Plaket Kancing", Scope: srgentities.ScopePerItem, Amount: 10000, Description: "Interlining & penyelesaian plaket kancing per model.", Status: srgentities.StatusActive},
	{Name: "Kancing Kayu Custom", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Kancing kayu ukir logo per model.", Status: srgentities.StatusArchived},
	{Name: "Kancing Logam Custom", Scope: srgentities.ScopePerItem, Amount: 14000, Description: "Snap button logam antik per model.", Status: srgentities.StatusArchived},
	{Name: "Eyelet Logam", Scope: srgentities.ScopePerItem, Amount: 6000, Description: "Lubang eyelet logam untuk tali serut per model.", Status: srgentities.StatusActive},
	{Name: "Hanging Loop", Scope: srgentities.ScopePerItem, Amount: 4000, Description: "Gantungan kain di dalam kerah per model.", Status: srgentities.StatusActive},
	{Name: "Label Woven Custom", Scope: srgentities.ScopePerItem, Amount: 7000, Description: "Label tenun merek di belakang kerah per model.", Status: srgentities.StatusActive},
	{Name: "Label Print Kain Satin", Scope: srgentities.ScopePerItem, Amount: 4000, Description: "Label cetak satin lembut per model.", Status: srgentities.StatusActive},
	{Name: "Desain Hangtag Custom", Scope: srgentities.ScopePerItem, Amount: 40000, Description: "Desain + cetak hangtag karton tebal per model.", Status: srgentities.StatusActive},
	{Name: "Desain Polybag Custom", Scope: srgentities.ScopePerItem, Amount: 40000, Description: "Desain + cetak polybag bermerek per model.", Status: srgentities.StatusActive},
	{Name: "Lining Dalam Jaket", Scope: srgentities.ScopePerItem, Amount: 20000, Description: "Lining polyester full dalam jaket per model.", Status: srgentities.StatusActive},
	{Name: "Lining Hood", Scope: srgentities.ScopePerItem, Amount: 12000, Description: "Lining kontras di bagian dalam hood per model.", Status: srgentities.StatusActive},
	{Name: "Bantalan Bahu", Scope: srgentities.ScopePerItem, Amount: 8000, Description: "Shoulder pad untuk blazer/kemeja formal per model.", Status: srgentities.StatusActive},
	{Name: "Karet Pinggang", Scope: srgentities.ScopePerItem, Amount: 8000, Description: "Karet elastis pada pinggang celana/jaket per model.", Status: srgentities.StatusActive},
	{Name: "Tali Pinggang Custom", Scope: srgentities.ScopePerItem, Amount: 10000, Description: "Tali pinggang kain dengan buckle per model.", Status: srgentities.StatusActive},
	{Name: "Velcro Penutup", Scope: srgentities.ScopePerItem, Amount: 6000, Description: "Velcro untuk manset atau penutup saku per model.", Status: srgentities.StatusActive},
}
