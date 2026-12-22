package validation_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	_ "github.com/hikuga/sewerp/backend/internal/modules/billing/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/pricelists/model"
	_ "github.com/hikuga/sewerp/backend/internal/modules/surcharges/model"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	enumTagPattern  = regexp.MustCompile(`enum=([A-Za-z0-9_.]+)`)
	oneofTagPattern = regexp.MustCompile(`oneof=`)
)

// TestEnumTagsRegistered guards against typos in `validate:"...,enum=<key>"` tags
// and against reintroducing hardcoded `oneof=` allow-lists.
func TestEnumTagsRegistered(t *testing.T) {
	root := filepath.Join("..", "..", "internal")

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(raw)

		if oneofTagPattern.MatchString(content) {
			t.Errorf("%s still uses a hardcoded oneof= validation tag", path)
		}

		for _, match := range enumTagPattern.FindAllStringSubmatch(content, -1) {
			key := match[1]
			if _, ok := sharedmodel.EnumValues(key); !ok {
				t.Errorf("%s references unregistered enum key %q", path, key)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
}
