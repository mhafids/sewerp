package database

import (
	"testing"

	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
)

func TestSurchargeSeedDataMeetsMinimum(t *testing.T) {
	if len(surchargeSeedData) < MinSurchargeSeed {
		t.Fatalf("dataset surcharge seed = %d, ingin minimal %d", len(surchargeSeedData), MinSurchargeSeed)
	}
}

func TestSurchargeSeedDataUniqueNamesPerScope(t *testing.T) {
	if err := validateSurchargeSeedData(surchargeSeedData); err != nil {
		t.Fatalf("dataset tidak valid: %v", err)
	}
}

func TestSurchargeSeedDataHasAllScopes(t *testing.T) {
	counts := map[srgentities.SurchargeScope]int{}
	for _, s := range surchargeSeedData {
		counts[s.Scope]++
	}
	for _, scope := range []srgentities.SurchargeScope{srgentities.ScopePerSize, srgentities.ScopePerItem, srgentities.ScopePerOrder} {
		if counts[scope] == 0 {
			t.Errorf("scope %s tidak memiliki satu pun kasus", scope)
		}
	}
}

func TestSurchargeSeedDataSaneAmountsAndStatus(t *testing.T) {
	for _, s := range surchargeSeedData {
		if s.Amount <= 0 {
			t.Errorf("surcharge %q amount = %d, harus > 0", s.Name, s.Amount)
		}
		if s.Status != srgentities.StatusActive && s.Status != srgentities.StatusArchived {
			t.Errorf("surcharge %q status tidak valid: %q", s.Name, s.Status)
		}
		if s.Name == "" || len(s.Name) > 120 {
			t.Errorf("surcharge %q panjang nama di luar batas 1-120", s.Name)
		}
		if s.Description == "" {
			t.Errorf("surcharge %q tanpa deskripsi", s.Name)
		}
	}
}

func TestSurchargeSeedDataScopeDistribution(t *testing.T) {
	counts := map[srgentities.SurchargeScope]int{}
	for _, s := range surchargeSeedData {
		counts[s.Scope]++
	}
	t.Logf("distribusi: per_size=%d per_item=%d per_order=%d total=%d",
		counts[srgentities.ScopePerSize], counts[srgentities.ScopePerItem],
		counts[srgentities.ScopePerOrder], len(surchargeSeedData))
}
