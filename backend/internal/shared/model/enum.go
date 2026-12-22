package model

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Enum keys shared across modules. Module-specific keys live in each module's
// enums.go and are registered from init().
const (
	EnumSortDir        = "sort_dir"
	EnumPerPage        = "per_page"
	EnumBooleanFlag    = "boolean_flag"
	EnumYesNoAll       = "yes_no_all"
	EnumArchivedFilter = "archived_filter"
	EnumAddressType    = "address_type"

	EnumMimeWebP   = "mime.webp"
	EnumMimeImage  = "mime.image"
	EnumMimeMockup = "mime.mockup"
	EnumMimeUpload = "mime.upload"
	EnumMimeFilter = "mime.filter"
)

// MIME values shared by request validation and runtime checks.
const (
	MimeImageJPEG      = "image/jpeg"
	MimeImagePNG       = "image/png"
	MimeImageGIF       = "image/gif"
	MimeImageWebP      = "image/webp"
	MimeApplicationPDF = "application/pdf"
)

// Common filter/sort tokens used by list endpoints.
const (
	FilterAll       = "all"
	FilterAllUnpaid = "all_unpaid"
	SortAsc         = "asc"
	SortDesc        = "desc"
)

var enumRegistry = struct {
	sync.RWMutex
	values map[string][]string
	set    map[string]map[string]struct{}
}{
	values: map[string][]string{},
	set:    map[string]map[string]struct{}{},
}

// RegisterEnum records the allowed values for a validation key. Registering the
// same key twice with an identical value set is a no-op; registering a key with
// a different value set panics so conflicting definitions fail loudly at boot.
func RegisterEnum(key string, values ...string) {
	if key == "" {
		panic("sharedmodel: enum key must not be empty")
	}
	if len(values) == 0 {
		panic(fmt.Sprintf("sharedmodel: enum %q has no values", key))
	}

	set := make(map[string]struct{}, len(values))
	ordered := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			panic(fmt.Sprintf("sharedmodel: enum %q contains an empty value", key))
		}
		if _, dup := set[v]; dup {
			continue
		}
		set[v] = struct{}{}
		ordered = append(ordered, v)
	}

	enumRegistry.Lock()
	defer enumRegistry.Unlock()
	if existing, ok := enumRegistry.set[key]; ok {
		if !sameEnumSet(existing, set) {
			panic(fmt.Sprintf("sharedmodel: enum %q already registered with different values", key))
		}
		return
	}
	enumRegistry.set[key] = set
	enumRegistry.values[key] = ordered
}

// RegisterFilterEnum registers an enum that also accepts the "all" filter token.
func RegisterFilterEnum(key string, values ...string) {
	RegisterEnum(key, append([]string{FilterAll}, values...)...)
}

// EnumValues returns the allowed values for a key in registration order.
func EnumValues(key string) ([]string, bool) {
	enumRegistry.RLock()
	defer enumRegistry.RUnlock()
	values, ok := enumRegistry.values[key]
	if !ok {
		return nil, false
	}
	return append([]string(nil), values...), true
}

// IsEnumValue reports whether value is allowed for the registered key.
func IsEnumValue(key, value string) bool {
	enumRegistry.RLock()
	defer enumRegistry.RUnlock()
	set, ok := enumRegistry.set[key]
	if !ok {
		return false
	}
	_, ok = set[value]
	return ok
}

// EnumReason renders the validation message for a registered key.
func EnumReason(key string) string {
	values, ok := EnumValues(key)
	if !ok {
		return fmt.Sprintf("unknown enum reference %q", key)
	}
	return "must be one of: " + strings.Join(values, " ")
}

// RegisteredEnumKeys returns every registered key in sorted order.
func RegisteredEnumKeys() []string {
	enumRegistry.RLock()
	defer enumRegistry.RUnlock()
	keys := make([]string, 0, len(enumRegistry.values))
	for key := range enumRegistry.values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sameEnumSet(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for v := range a {
		if _, ok := b[v]; !ok {
			return false
		}
	}
	return true
}

func init() {
	RegisterEnum(EnumSortDir, SortAsc, SortDesc)
	RegisterEnum(EnumPerPage, "10", "20", "50", "100")
	RegisterEnum(EnumBooleanFlag, "true", "false", "1", "0", "yes", "no")
	RegisterEnum(EnumYesNoAll, FilterAll, "yes", "no")
	RegisterEnum(EnumArchivedFilter, "active", "archived", FilterAll)
	RegisterEnum(EnumAddressType, FilterAll, "multi", "single")
	RegisterEnum(EnumMimeWebP, MimeImageWebP)
	RegisterEnum(EnumMimeImage, MimeImageJPEG, MimeImagePNG, MimeImageWebP)
	RegisterEnum(EnumMimeMockup, MimeImageWebP, MimeApplicationPDF)
	RegisterEnum(EnumMimeUpload, MimeImagePNG, MimeImageJPEG, MimeImageGIF, MimeImageWebP, MimeApplicationPDF)
	RegisterEnum(EnumMimeFilter, FilterAll, MimeImageWebP, MimeApplicationPDF)
}
