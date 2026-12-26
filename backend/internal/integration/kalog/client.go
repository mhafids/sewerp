// Package kalog implements the official kailogistik.id web form flow for
// checking shipping rates and tracking numbers. KAI Logistik does not expose a
// public partner API to SewERP, so this client drives the same public forms a
// browser would: fetch a session-bound webtoken, then submit the form.
package kalog

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://kailogistik.id"
	defaultUA      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"

	tariffPath   = "/layanan/kalog-express/cek-tarif"
	trackingPath = "/layanan/kalog-express/cek-resi"
)

// The origin server omits the Sectigo intermediate certificate from its TLS
// chain. Loading the public intermediate (from the certificate AIA) into the
// trust pool lets Go verify the chain without disabling TLS verification.
const sectigoIntermediatePEM = `-----BEGIN CERTIFICATE-----
MIIDXzCCAuagAwIBAgIQNuBZ7YiN1Xrt1XC2cn+b2jAKBggqhkjOPQQDAzBfMQsw
CQYDVQQGEwJHQjEYMBYGA1UEChMPU2VjdGlnbyBMaW1pdGVkMTYwNAYDVQQDEy1T
ZWN0aWdvIFB1YmxpYyBTZXJ2ZXIgQXV0aGVudGljYXRpb24gUm9vdCBFNDYwHhcN
MjEwMzIyMDAwMDAwWhcNMzYwMzIxMjM1OTU5WjBgMQswCQYDVQQGEwJHQjEYMBYG
A1UEChMPU2VjdGlnbyBMaW1pdGVkMTcwNQYDVQQDEy5TZWN0aWdvIFB1YmxpYyBT
ZXJ2ZXIgQXV0aGVudGljYXRpb24gQ0EgRFYgRTM2MFkwEwYHKoZIzj0CAQYIKoZI
zj0DAQcDQgAEaKGnbAUnBYljHDmn/yUhxe3TLxKYuyzc9VXoSaCEV5F73Fhfa/Si
/RMsmwTFW3R9s7J6JpYZFmu4do3vk/Vgl6OCAYEwggF9MB8GA1UdIwQYMBaAFNEi
2kxZ8UtfJjiqndbu6w3D+6lhMB0GA1UdDgQWBBQXmagEwW/kLXCoChA9A9PpGrgm
YzAOBgNVHQ8BAf8EBAMCAYYwEgYDVR0TAQH/BAgwBgEB/wIBADAdBgNVHSUEFjAU
BggrBgEFBQcDAQYIKwYBBQUHAwIwGwYDVR0gBBQwEjAGBgRVHSAAMAgGBmeBDAEC
ATBUBgNVHR8ETTBLMEmgR6BFhkNodHRwOi8vY3JsLnNlY3RpZ28uY29tL1NlY3Rp
Z29QdWJsaWNTZXJ2ZXJBdXRoZW50aWNhdGlvblJvb3RFNDYuY3JsMIGEBggrBgEF
BQcBAQR4MHYwTwYIKwYBBQUHMAKGQ2h0dHA6Ly9jcnQuc2VjdGlnby5jb20vU2Vj
dGlnb1B1YmxpY1NlcnZlckF1dGhlbnRpY2F0aW9uUm9vdEU0Ni5wN2MwIwYIKwYB
BQUHMAGGF2h0dHA6Ly9vY3NwLnNlY3RpZ28uY29tMAoGCCqGSM49BAMDA2cAMGQC
MFsKnBQDh64l+v+aUYWjDCJKQMxHUUGmcwAYDIjJ9pbRYItMCIx5xu0oUb6sIfTX
qQIwPddcsDE4KdeLu1hJdpHgdLvsHAK3vygyLGujMU9xBJCDackRT93VHEE0gppg
NqdV
-----END CERTIFICATE-----`

type APIError struct {
	HTTPStatus int
	NotFound   bool
	Message    string
}

func (e *APIError) Error() string {
	if e.HTTPStatus > 0 {
		return fmt.Sprintf("kalog error (HTTP %d): %s", e.HTTPStatus, e.Message)
	}
	return "kalog error: " + e.Message
}

func IsNotFound(err error) bool {
	ae, ok := err.(*APIError)
	return ok && ae.NotFound
}

type Client struct {
	baseURL   string
	timeout   time.Duration
	transport *http.Transport

	mu        sync.Mutex
	options   *Options
	optionsAt time.Time
}

type Option struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type Options struct {
	Products     []Option `json:"products"`
	Origins      []Option `json:"origins"`
	Destinations []Option `json:"destinations"`
}

type RateRequest struct {
	ProductCode     string
	OriginCode      string
	DestinationCode string
	WeightKG        int
}

type RateResult struct {
	Price            int64
	ProductCode      string
	ProductLabel     string
	OriginCode       string
	OriginLabel      string
	DestinationCode  string
	DestinationLabel string
	WeightKG         int
}

type TrackingEvent struct {
	Status    string
	Note      string
	UpdatedAt string
	Occurred  time.Time
	HasTime   bool
}

type TrackingResult struct {
	TrackingNumber string
	Status         string
	History        []TrackingEvent
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	pool.AppendCertsFromPEM([]byte(sectigoIntermediatePEM))
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		Proxy:           http.ProxyFromEnvironment,
	}
	return &Client{baseURL: baseURL, timeout: timeout, transport: transport}
}

func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

func (c *Client) newHTTPClient() (*http.Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &http.Client{Timeout: c.timeout, Transport: c.transport, Jar: jar}, nil
}

func (c *Client) getPage(ctx context.Context, httpClient *http.Client, path string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", defaultUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ambil halaman KALOG: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("baca halaman KALOG: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &APIError{HTTPStatus: resp.StatusCode, Message: "gagal membuka halaman KALOG"}
	}
	return string(raw), nil
}

func (c *Client) postForm(ctx context.Context, httpClient *http.Client, path string, form url.Values) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", defaultUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", c.baseURL+path)
	req.Header.Set("Origin", c.baseURL)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("kirim form KALOG: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("baca respons KALOG: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &APIError{HTTPStatus: resp.StatusCode, Message: "form KALOG ditolak server"}
	}
	return string(raw), nil
}

var (
	reWebtoken = regexp.MustCompile(`(?is)<input[^>]*name=["']webtoken["'][^>]*value=["']([^"']+)["']`)
	reSelect   = func(name string) *regexp.Regexp {
		return regexp.MustCompile(`(?is)<select[^>]*name=["']` + regexp.QuoteMeta(name) + `["'][^>]*>(.*?)</select>`)
	}
	reOption = regexp.MustCompile(`(?is)<option[^>]*value=["']([^"']*)["'][^>]*>(.*?)</option>`)
	reTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace  = regexp.MustCompile(`\s+`)
)

func scrapeWebtoken(page string) (string, error) {
	m := reWebtoken.FindStringSubmatch(page)
	if len(m) < 2 || strings.TrimSpace(m[1]) == "" {
		return "", &APIError{Message: "token form KALOG tidak ditemukan"}
	}
	return html.UnescapeString(strings.TrimSpace(m[1])), nil
}

func cleanText(s string) string {
	s = reTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(s, " "))
}

func parseSelectOptions(page, name string) []Option {
	m := reSelect(name).FindStringSubmatch(page)
	if len(m) < 2 {
		return []Option{}
	}
	matches := reOption.FindAllStringSubmatch(m[1], -1)
	out := make([]Option, 0, len(matches))
	for _, om := range matches {
		code := strings.TrimSpace(html.UnescapeString(om[1]))
		label := cleanText(om[2])
		if code == "" || label == "" {
			continue
		}
		out = append(out, Option{Code: code, Label: label})
	}
	return out
}

// GetOptions loads the product/origin/destination dropdowns from the tariff
// form. Results are cached briefly because the list is large and static.
func (c *Client) GetOptions(ctx context.Context) (Options, error) {
	c.mu.Lock()
	if c.options != nil && time.Since(c.optionsAt) < 10*time.Minute {
		opts := *c.options
		c.mu.Unlock()
		return opts, nil
	}
	c.mu.Unlock()

	httpClient, err := c.newHTTPClient()
	if err != nil {
		return Options{}, err
	}
	page, err := c.getPage(ctx, httpClient, tariffPath)
	if err != nil {
		return Options{}, err
	}
	opts := Options{
		Products:     parseSelectOptions(page, "product"),
		Origins:      parseSelectOptions(page, "origin"),
		Destinations: parseSelectOptions(page, "destination"),
	}
	if len(opts.Products) == 0 || len(opts.Origins) == 0 || len(opts.Destinations) == 0 {
		return Options{}, &APIError{Message: "daftar layanan KALOG tidak ditemukan di halaman"}
	}
	c.mu.Lock()
	c.options = &opts
	c.optionsAt = time.Now()
	c.mu.Unlock()
	return opts, nil
}

func optionLabel(options []Option, code string) string {
	for _, o := range options {
		if o.Code == code {
			return o.Label
		}
	}
	return ""
}

var reCostH2 = regexp.MustCompile(`(?is)<div[^>]*class=["'][^"']*cost-result[^"']*["'][^>]*>.*?<h2[^>]*>(.*?)</h2>`)
var reRupiah = regexp.MustCompile(`(?i)Rp\s*([0-9][0-9\.]*)`)

func parseRupiah(raw string) (int64, bool) {
	text := cleanText(raw)
	m := reRupiah.FindStringSubmatch(text)
	if len(m) < 2 {
		return 0, false
	}
	digits := strings.ReplaceAll(m[1], ".", "")
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// GetRate submits the public tariff form and parses the estimated price.
func (c *Client) GetRate(ctx context.Context, req RateRequest) (RateResult, error) {
	if strings.TrimSpace(req.ProductCode) == "" || strings.TrimSpace(req.OriginCode) == "" || strings.TrimSpace(req.DestinationCode) == "" {
		return RateResult{}, &APIError{Message: "produk, asal, dan tujuan KALOG wajib diisi"}
	}
	if req.WeightKG < 1 {
		req.WeightKG = 1
	}
	httpClient, err := c.newHTTPClient()
	if err != nil {
		return RateResult{}, err
	}
	page, err := c.getPage(ctx, httpClient, tariffPath)
	if err != nil {
		return RateResult{}, err
	}
	token, err := scrapeWebtoken(page)
	if err != nil {
		return RateResult{}, err
	}
	form := url.Values{}
	form.Set("webtoken", token)
	form.Set("product", req.ProductCode)
	form.Set("origin", req.OriginCode)
	form.Set("destination", req.DestinationCode)
	form.Set("weight", strconv.Itoa(req.WeightKG))
	form.Set("fstime", "")
	resp, err := c.postForm(ctx, httpClient, tariffPath, form)
	if err != nil {
		return RateResult{}, err
	}
	var price int64
	if m := reCostH2.FindStringSubmatch(resp); len(m) >= 2 {
		if p, ok := parseRupiah(m[1]); ok {
			price = p
		}
	}
	if price <= 0 {
		// Fall back to the documented h2 Rupiah pattern anywhere in the page.
		reAnyH2 := regexp.MustCompile(`(?is)<h2[^>]*>([^<]*Rp[^<]*)</h2>`)
		if m := reAnyH2.FindStringSubmatch(resp); len(m) >= 2 {
			if p, ok := parseRupiah(m[1]); ok {
				price = p
			}
		}
	}
	if price <= 0 {
		return RateResult{}, &APIError{Message: "estimasi tarif KALOG tidak ditemukan pada respons"}
	}

	opts, _ := c.GetOptions(ctx)
	return RateResult{
		Price:            price,
		ProductCode:      req.ProductCode,
		ProductLabel:     optionLabel(opts.Products, req.ProductCode),
		OriginCode:       req.OriginCode,
		OriginLabel:      optionLabel(opts.Origins, req.OriginCode),
		DestinationCode:  req.DestinationCode,
		DestinationLabel: optionLabel(opts.Destinations, req.DestinationCode),
		WeightKG:         req.WeightKG,
	}, nil
}

var (
	reOrangeSpan = regexp.MustCompile(`(?is)<span[^>]*class=["'][^"']*text-orange[^"']*["'][^>]*>(.*?)</span>`)
	reTrTitle    = regexp.MustCompile(`(?is)<p[^>]*class=["'][^"']*tr-title[^"']*["'][^>]*>(.*?)</p>`)
	reTrDesc     = regexp.MustCompile(`(?is)<p[^>]*class=["'][^"']*tr-desc[^"']*["'][^>]*>(.*?)</p>`)
	reDay        = regexp.MustCompile(`(?is)<p[^>]*class=["'][^"']*day[^"']*["'][^>]*>(.*?)</p>`)
	reDate       = regexp.MustCompile(`(?is)<p[^>]*class=["'][^"']*date[^"']*["'][^>]*>(.*?)</p>`)
)

var indonesianMonths = map[string]time.Month{
	"januari": time.January, "februari": time.February, "maret": time.March,
	"april": time.April, "mei": time.May, "juni": time.June,
	"juli": time.July, "agustus": time.August, "september": time.September,
	"oktober": time.October, "november": time.November, "desember": time.December,
}

func parseIndonesianDateTime(dateStr, timeStr string) (time.Time, bool) {
	dateStr = strings.ToLower(cleanText(dateStr))
	timeStr = cleanText(timeStr)
	parts := strings.Fields(dateStr)
	if len(parts) != 3 {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(parts[0])
	if err != nil {
		return time.Time{}, false
	}
	month, ok := indonesianMonths[parts[1]]
	if !ok {
		return time.Time{}, false
	}
	year, err := strconv.Atoi(parts[2])
	if err != nil {
		return time.Time{}, false
	}
	hour, minute := 0, 0
	if timeStr != "" {
		tparts := strings.Split(timeStr, ":")
		if len(tparts) >= 2 {
			hour, _ = strconv.Atoi(strings.TrimSpace(tparts[0]))
			minute, _ = strconv.Atoi(strings.TrimSpace(tparts[1]))
		}
	}
	wib := time.FixedZone("WIB", 7*3600)
	return time.Date(year, month, day, hour, minute, 0, 0, wib), true
}

func parseTracking(page, trackingNumber string) (TrackingResult, error) {
	if strings.Contains(page, "class=\"nf-result") || strings.Contains(page, "class='nf-result") ||
		strings.Contains(page, "No. Resi / BTT tidak ditemukan") {
		return TrackingResult{}, &APIError{NotFound: true, Message: "No. Resi / BTT tidak ditemukan"}
	}
	idx := strings.Index(page, "tracking-result")
	if idx < 0 {
		return TrackingResult{}, &APIError{Message: "hasil cek resi KALOG tidak ditemukan pada respons"}
	}
	section := page[idx:]
	// Trim page footer so only the tracking markup remains.
	if cut := strings.Index(section, "</section>"); cut >= 0 {
		section = section[:cut]
	}
	if cut := strings.Index(section, "<footer"); cut >= 0 {
		section = section[:cut]
	}
	parts := strings.Split(section, "tr-content")
	history := make([]TrackingEvent, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		chunk := parts[i]
		if next := strings.Index(chunk, "tr-content"); next >= 0 {
			chunk = chunk[:next]
		}
		title := ""
		if m := reTrTitle.FindStringSubmatch(chunk); len(m) >= 2 {
			title = cleanText(m[1])
		}
		status := ""
		if m := reOrangeSpan.FindStringSubmatch(chunk); len(m) >= 2 {
			status = cleanText(m[1])
		}
		if status == "" && title != "" {
			status = strings.TrimSpace(strings.SplitN(title, ",", 2)[0])
		}
		titleNote := ""
		if idx := strings.Index(title, ","); idx >= 0 {
			titleNote = strings.TrimSpace(strings.TrimPrefix(title[idx:], ","))
			titleNote = strings.TrimPrefix(titleNote, "-")
			titleNote = strings.TrimSpace(titleNote)
		}
		if titleNote == "-" {
			titleNote = ""
		}
		descs := reTrDesc.FindAllStringSubmatch(chunk, -1)
		location := ""
		timeStr := ""
		if len(descs) >= 1 {
			location = cleanText(descs[0][1])
		}
		if len(descs) >= 2 {
			timeStr = cleanText(descs[len(descs)-1][1])
		}
		dateStr := ""
		if m := reDate.FindStringSubmatch(chunk); len(m) >= 2 {
			dateStr = cleanText(m[1])
		}
		if m := reDate.FindStringSubmatch(chunk); len(m) >= 2 {
			dateStr = cleanText(m[1])
		}
		noteParts := make([]string, 0, 2)
		if titleNote != "" {
			noteParts = append(noteParts, titleNote)
		}
		if location != "" {
			noteParts = append(noteParts, location)
		}
		note := strings.Join(noteParts, " · ")
		displayTime := ""
		if dateStr != "" {
			displayTime = strings.TrimSpace(dateStr + " " + timeStr)
		} else if timeStr != "" {
			displayTime = timeStr
		}
		occurred, ok := parseIndonesianDateTime(dateStr, timeStr)
		history = append(history, TrackingEvent{
			Status:    status,
			Note:      note,
			UpdatedAt: displayTime,
			Occurred:  occurred,
			HasTime:   ok,
		})
	}
	if len(history) == 0 {
		return TrackingResult{}, &APIError{Message: "riwayat cek resi KALOG kosong"}
	}
	latest := history[len(history)-1]
	return TrackingResult{
		TrackingNumber: trackingNumber,
		Status:         latest.Status,
		History:        history,
	}, nil
}

// Track submits the public tracking form and parses the tracking history.
func (c *Client) Track(ctx context.Context, trackingNumber string) (TrackingResult, error) {
	trackingNumber = strings.ToUpper(strings.TrimSpace(trackingNumber))
	if trackingNumber == "" {
		return TrackingResult{}, &APIError{Message: "nomor resi KALOG wajib diisi"}
	}
	httpClient, err := c.newHTTPClient()
	if err != nil {
		return TrackingResult{}, err
	}
	page, err := c.getPage(ctx, httpClient, trackingPath)
	if err != nil {
		return TrackingResult{}, err
	}
	token, err := scrapeWebtoken(page)
	if err != nil {
		return TrackingResult{}, err
	}
	form := url.Values{}
	form.Set("webtoken", token)
	form.Set("btt_no", trackingNumber)
	form.Set("fstime", "")
	resp, err := c.postForm(ctx, httpClient, trackingPath, form)
	if err != nil {
		return TrackingResult{}, err
	}
	return parseTracking(resp, trackingNumber)
}
