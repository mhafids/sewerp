package database

import srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"

type surchargeSeed struct {
	Name        string
	Scope       srgentities.SurchargeScope
	Amount      int64
	Description string
	Status      srgentities.SurchargeStatus
}

// surchargeSeedSize mengelompokkan kasus per_size: biaya tambahan per potong
// untuk baris ukuran tertentu (dikalikan qty saat menghitung total).
var surchargeSeedSize = []surchargeSeed{
	{Name: "Ukuran XXL", Scope: srgentities.ScopePerSize, Amount: 10000, Description: "Tambahan kain & penyesuaian pola untuk ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran 3XL", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Tambahan kain & penyesuaian pola untuk ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran 4XL", Scope: srgentities.ScopePerSize, Amount: 25000, Description: "Tambahan kain & penyesuaian pola untuk ukuran 4XL per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran 5XL", Scope: srgentities.ScopePerSize, Amount: 35000, Description: "Tambahan kain & penyesuaian pola untuk ukuran 5XL per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran 6XL", Scope: srgentities.ScopePerSize, Amount: 45000, Description: "Tambahan kain & penyesuaian pola untuk ukuran 6XL per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran 7XL", Scope: srgentities.ScopePerSize, Amount: 55000, Description: "Tambahan kain & penyesuaian pola untuk ukuran 7XL per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran Jumbo 8XL", Scope: srgentities.ScopePerSize, Amount: 70000, Description: "Konsumsi kain hampir dua kali lipat untuk ukuran jumbo 8XL per potong.", Status: srgentities.StatusActive},
	{Name: "Big Size Custom di Atas 8XL", Scope: srgentities.ScopePerSize, Amount: 90000, Description: "Pola buatan khusus untuk ukuran di atas 8XL per potong.", Status: srgentities.StatusActive},
	{Name: "Kaos Oversize XXL", Scope: srgentities.ScopePerSize, Amount: 12000, Description: "Pola boxy fit lebar untuk kaos oversize XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Kaos Oversize 3XL", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Pola boxy fit lebar untuk kaos oversize 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Kaos Oversize 4XL", Scope: srgentities.ScopePerSize, Amount: 28000, Description: "Pola boxy fit lebar untuk kaos oversize 4XL per potong.", Status: srgentities.StatusActive},
	{Name: "Polo Shirt XXL", Scope: srgentities.ScopePerSize, Amount: 12000, Description: "Tambahan kerah & kain polo ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Polo Shirt 3XL", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Tambahan kerah & kain polo ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Polo Shirt 4XL", Scope: srgentities.ScopePerSize, Amount: 28000, Description: "Tambahan kerah & kain polo ukuran 4XL per potong.", Status: srgentities.StatusActive},
	{Name: "Kemeja XXL", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Tambahan kain kemeja ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Kemeja 3XL", Scope: srgentities.ScopePerSize, Amount: 22000, Description: "Tambahan kain kemeja ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Kemeja 4XL", Scope: srgentities.ScopePerSize, Amount: 32000, Description: "Tambahan kain kemeja ukuran 4XL per potong.", Status: srgentities.StatusActive},
	{Name: "Hoodie XXL", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Tambahan fleece & hood untuk hoodie ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Hoodie 3XL", Scope: srgentities.ScopePerSize, Amount: 26000, Description: "Tambahan fleece & hood untuk hoodie ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Hoodie 4XL", Scope: srgentities.ScopePerSize, Amount: 36000, Description: "Tambahan fleece & hood untuk hoodie ukuran 4XL per potong.", Status: srgentities.StatusActive},
	{Name: "Sweater XXL", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Tambahan kain rajut untuk sweater ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Sweater 3XL", Scope: srgentities.ScopePerSize, Amount: 22000, Description: "Tambahan kain rajut untuk sweater ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Jaket Bomber XXL", Scope: srgentities.ScopePerSize, Amount: 20000, Description: "Tambahan bahan parasut & lining untuk bomber XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Jaket Bomber 3XL", Scope: srgentities.ScopePerSize, Amount: 30000, Description: "Tambahan bahan parasut & lining untuk bomber 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Jaket Denim XXL", Scope: srgentities.ScopePerSize, Amount: 25000, Description: "Tambahan denim 12 oz untuk jaket ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Jaket Denim 3XL", Scope: srgentities.ScopePerSize, Amount: 38000, Description: "Tambahan denim 12 oz untuk jaket ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Jersey Sepeda XXL", Scope: srgentities.ScopePerSize, Amount: 12000, Description: "Tambahan kain dry-fit untuk jersey sepeda XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Jersey Sepeda 3XL", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Tambahan kain dry-fit untuk jersey sepeda 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Jersey Futsal XXL", Scope: srgentities.ScopePerSize, Amount: 10000, Description: "Tambahan kain jersey untuk ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Jersey Futsal 3XL", Scope: srgentities.ScopePerSize, Amount: 16000, Description: "Tambahan kain jersey untuk ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Celana Training XXL", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Tambahan kain tracktop ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Celana Training 3XL", Scope: srgentities.ScopePerSize, Amount: 22000, Description: "Tambahan kain tracktop ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Rompi Kerja XXL", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Tambahan kain rompi lapangan ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Rompi Kerja 3XL", Scope: srgentities.ScopePerSize, Amount: 22000, Description: "Tambahan kain rompi lapangan ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Plus Size Wanita XXL", Scope: srgentities.ScopePerSize, Amount: 14000, Description: "Penyesuaian pola payudara & pinggang untuk plus size XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Plus Size Wanita 3XL", Scope: srgentities.ScopePerSize, Amount: 20000, Description: "Penyesuaian pola payudara & pinggang untuk plus size 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Plus Size Wanita 4XL", Scope: srgentities.ScopePerSize, Amount: 30000, Description: "Penyesuaian pola payudara & pinggang untuk plus size 4XL per potong.", Status: srgentities.StatusActive},
	{Name: "Gamis Jumbo", Scope: srgentities.ScopePerSize, Amount: 30000, Description: "Tambahan kain busana muslim jumbo per potong.", Status: srgentities.StatusActive},
	{Name: "Abaya Jumbo", Scope: srgentities.ScopePerSize, Amount: 35000, Description: "Tambahan kain abaya ukuran jumbo per potong.", Status: srgentities.StatusActive},
	{Name: "Mukena Jumbo", Scope: srgentities.ScopePerSize, Amount: 25000, Description: "Tambahan kain mukena ukuran jumbo per potong.", Status: srgentities.StatusActive},
	{Name: "Seragam Sekolah Big Size", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Tambahan kain seragam sekolah untuk siswa bertubuh besar per potong.", Status: srgentities.StatusActive},
	{Name: "Baju Koko XXL", Scope: srgentities.ScopePerSize, Amount: 12000, Description: "Tambahan kain koko payet/polo ukuran XXL per potong.", Status: srgentities.StatusActive},
	{Name: "Baju Koko 3XL", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Tambahan kain koko payet/polo ukuran 3XL per potong.", Status: srgentities.StatusActive},
	{Name: "Daster Jumbo", Scope: srgentities.ScopePerSize, Amount: 20000, Description: "Tambahan kain daster rayon ukuran jumbo per potong.", Status: srgentities.StatusActive},
	{Name: "Kaos Oblong Big Size", Scope: srgentities.ScopePerSize, Amount: 10000, Description: "Tambahan kain kaos oblong ukuran besar per potong.", Status: srgentities.StatusArchived},
	{Name: "Seragam Lapangan Big Size", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Tambahan kain seragam lapangan ukuran besar per potong.", Status: srgentities.StatusArchived},
	{Name: "Baju Couple Jumbo", Scope: srgentities.ScopePerSize, Amount: 25000, Description: "Tambahan kain pasangan couple ukuran jumbo per potong.", Status: srgentities.StatusArchived},
	{Name: "Panjang Badan Custom +5 cm", Scope: srgentities.ScopePerSize, Amount: 8000, Description: "Perpanjangan pola badan 5 cm dari standar per potong.", Status: srgentities.StatusActive},
	{Name: "Panjang Badan Custom +10 cm", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Perpanjangan pola badan 10 cm dari standar per potong.", Status: srgentities.StatusActive},
	{Name: "Panjang Lengan Custom", Scope: srgentities.ScopePerSize, Amount: 10000, Description: "Penyesuaian panjang lengan di luar gradasi standar per potong.", Status: srgentities.StatusActive},
	{Name: "Lingkar Dada Ekstra", Scope: srgentities.ScopePerSize, Amount: 12000, Description: "Tambahan lingkar dada di luar tabel ukuran per potong.", Status: srgentities.StatusActive},
	{Name: "Panjang Celana Custom", Scope: srgentities.ScopePerSize, Amount: 10000, Description: "Perpanjangan atau pemendekan celana di luar standar per potong.", Status: srgentities.StatusActive},
	{Name: "Ukuran Anak Special Fit", Scope: srgentities.ScopePerSize, Amount: 8000, Description: "Pola khusus anak dengan kebutuhan fit khusus per potong.", Status: srgentities.StatusActive},
	{Name: "Big Size Bahan Fleece Tebal", Scope: srgentities.ScopePerSize, Amount: 20000, Description: "Konsumsi fleece 280 gsm lebih besar untuk ukuran besar per potong.", Status: srgentities.StatusActive},
	{Name: "Big Size Bahan Denim", Scope: srgentities.ScopePerSize, Amount: 25000, Description: "Konsumsi denim lebih besar untuk ukuran besar per potong.", Status: srgentities.StatusActive},
	{Name: "Big Size Bahan Parasut", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Konsumsi parasut/windproof lebih besar untuk ukuran besar per potong.", Status: srgentities.StatusActive},
	{Name: "Big Size Katun Premium", Scope: srgentities.ScopePerSize, Amount: 15000, Description: "Konsumsi combed premium lebih besar untuk ukuran besar per potong.", Status: srgentities.StatusActive},
	{Name: "Big Size Knit Rajut", Scope: srgentities.ScopePerSize, Amount: 18000, Description: "Konsumsi knit rajut lebih besar untuk ukuran besar per potong.", Status: srgentities.StatusActive},
	{Name: "Pola Adjust Rendah/Bertubuh Pendek", Scope: srgentities.ScopePerSize, Amount: 9000, Description: "Penyesuaian pola untuk proporsi badan pendek per potong.", Status: srgentities.StatusActive},
}
