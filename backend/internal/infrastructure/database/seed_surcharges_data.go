package database

import (
	"fmt"
)

// surchargeSeedData menggabungkan seluruh kasus surcharge real-world
// (per_size + per_item + per_order) menjadi satu dataset seed >= 200 entri.
var surchargeSeedData = appendSurcharges(surchargeSeedSize, surchargeSeedItem, surchargeSeedItemSetup, surchargeSeedOrder)

// MinSurchargeSeed adalah jumlah minimum kasus real-world yang wajib ada.
const MinSurchargeSeed = 200

func appendSurcharges(groups ...[]surchargeSeed) []surchargeSeed {
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	out := make([]surchargeSeed, 0, total)
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// SurchargeSeedCount mengembalikan jumlah kasus real-world pada dataset seed.
func SurchargeSeedCount() int {
	return len(surchargeSeedData)
}

// validateSurchargeSeedData memastikan dataset cukup banyak dan tidak ada
// nama maupun kombinasi nama+scope yang duplikat.
func validateSurchargeSeedData(data []surchargeSeed) error {
	if len(data) < MinSurchargeSeed {
		return fmt.Errorf("dataset surcharge seed hanya %d entri, minimal %d", len(data), MinSurchargeSeed)
	}
	seen := make(map[string]struct{}, len(data))
	for _, s := range data {
		key := string(s.Scope) + "|" + s.Name
		if _, dup := seen[key]; dup {
			return fmt.Errorf("surcharge seed duplikat: %s (%s)", s.Name, s.Scope)
		}
		seen[key] = struct{}{}
	}
	return nil
}
