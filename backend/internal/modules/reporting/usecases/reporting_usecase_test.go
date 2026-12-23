package usecases

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	"github.com/hikuga/sewerp/backend/internal/modules/reporting/entities"
)

func TestResolvePeriodRange(t *testing.T) {
	anchor := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)

	s, e, _, _, lbl := resolvePeriodRange(entities.PeriodDaily, anchor)
	require.Equal(t, 24*time.Hour, e.Sub(s))
	require.Contains(t, lbl, "Harian")

	s, e, _, _, lbl = resolvePeriodRange(entities.PeriodWeekly, anchor)
	require.Equal(t, 7*24*time.Hour, e.Sub(s))
	require.Contains(t, lbl, "Mingguan")

	s, e, _, _, lbl = resolvePeriodRange(entities.PeriodMonthly, anchor)
	require.Equal(t, 1, s.Day())
	require.Equal(t, time.January, e.Month())
	require.Contains(t, lbl, "Bulanan")

	s, e, _, _, lbl = resolvePeriodRange(entities.PeriodYearly, anchor)
	require.Equal(t, 2026, s.Year())
	require.Equal(t, 2027, e.Year())
	require.Contains(t, lbl, "Tahunan")
}

func TestBuildReportXLSX(t *testing.T) {
	preview := entities.ReportPreviewResult{
		Type:  entities.ReportFinance,
		Title: "Laporan Keuangan",
		Columns: []entities.ReportColumn{
			{Key: "order_number", Header: "No. Order", Format: "text"},
			{Key: "omset", Header: "Omset", Format: "currency"},
		},
		Rows: []map[string]any{
			{"order_number": "ORD-001", "omset": int64(1500000)},
		},
		Summary: map[string]any{
			"total_omset": int64(1500000),
		},
	}

	raw, err := BuildReportXLSX(preview, entities.ReportFilter{DateFrom: "2026-12-01", DateTo: "2026-12-12"})
	require.NoError(t, err)
	require.NotEmpty(t, raw)

	wb, err := excelize.OpenReader(bytes.NewReader(raw))
	require.NoError(t, err)
	defer func() { _ = wb.Close() }()

	v, err := wb.GetCellValue("Laporan", "A5")
	require.NoError(t, err)
	require.Equal(t, "ORD-001", v)
}
