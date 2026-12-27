package harilibur

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchNationalHolidays_IncludesCutiBersama(t *testing.T) {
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
	if len(items) != 3 {
		t.Fatalf("jumlah libur = %d, ingin 3 (libur_nasional & cuti_bersama, tanggal invalid dibuang)", len(items))
	}
	if items[0].Date != "2027-01-01" || items[0].Type != "libur_nasional" {
		t.Errorf("item[0] = %+v", items[0])
	}
	if items[1].Date != "2027-02-05" || items[1].Type != "cuti_bersama" {
		t.Errorf("item[1] = %+v", items[1])
	}
	if items[2].Date != "2027-03-10" || items[2].Type != "libur_nasional" {
		t.Errorf("item[2] = %+v", items[2])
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
