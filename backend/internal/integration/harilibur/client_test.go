package harilibur

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchNationalHolidays_ExcludesCutiBersama(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/libur-2027.json" {
			t.Errorf("path = %s, ingin /libur-2027.json", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"tahun": 2027,
			"hari": [
				{"tanggal":"2027-01-01","hari":"Jumat","jenis":"libur_nasional","nama":"Tahun Baru 2027"},
				{"tanggal":"2027-02-05","hari":"Jumat","jenis":"cuti_bersama","nama":"Cuti Bersama Imlek"},
				{"tanggal":"2027-03-10","hari":"Rabu","jenis":"libur_nasional","nama":"Idulfitri 1448 H"},
				{"tanggal":"bukan-tanggal","hari":"","jenis":"libur_nasional","nama":"Invalid"}
			]
		}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 0)
	items, err := client.FetchNationalHolidays(context.Background(), 2027)
	if err != nil {
		t.Fatalf("FetchNationalHolidays: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("jumlah libur = %d, ingin 2 (cuti bersama & tanggal invalid dibuang)", len(items))
	}
	if items[0].Date != "2027-01-01" || items[1].Date != "2027-03-10" {
		t.Errorf("libur = %+v", items)
	}
	for _, it := range items {
		if it.Date == "2027-02-05" {
			t.Fatal("cuti bersama tidak boleh masuk hasil")
		}
	}
}

func TestFetchNationalHolidays_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := NewClient(srv.URL, 0).FetchNationalHolidays(context.Background(), 2099); err == nil {
		t.Fatal("ingin error untuk status 404")
	}
}
