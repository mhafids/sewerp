package harilibur

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	calentities "github.com/hikuga/sewerp/backend/internal/modules/calendar/entities"
)

const DefaultBaseURL = "https://rust.am/data"

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, timeout time.Duration) Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return Client{baseURL: baseURL, http: &http.Client{Timeout: timeout}}
}

type yearPayload struct {
	Tahun int `json:"tahun"`
	Hari  []struct {
		Tanggal string `json:"tanggal"`
		Jenis   string `json:"jenis"`
		Nama    string `json:"nama"`
	} `json:"hari"`
}

// FetchNationalHolidays downloads the SKB 3 Menteri holiday list for the year
// and returns both libur_nasional and cuti_bersama entries.
func (c Client) FetchNationalHolidays(ctx context.Context, year int) ([]calentities.HolidayInput, error) {
	url := fmt.Sprintf("%s/libur-%d.json", c.baseURL, year)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build holiday request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch holidays %d: %w", year, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("fetch holidays %d: unexpected status %d: %s", year, resp.StatusCode, string(body))
	}
	var payload yearPayload
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode holidays %d: %w", year, err)
	}
	out := make([]calentities.HolidayInput, 0, len(payload.Hari))
	for _, h := range payload.Hari {
		if h.Jenis != calentities.HolidayTypeNational && h.Jenis != calentities.HolidayTypeCutiBersama {
			continue
		}
		if _, err := time.Parse("2006-01-02", h.Tanggal); err != nil {
			continue
		}
		out = append(out, calentities.HolidayInput{Date: h.Tanggal, Name: h.Nama, Type: h.Jenis})
	}
	return out, nil
}
