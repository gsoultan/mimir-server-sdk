package mimirsdk_test

import (
	"testing"

	mimirsdk "github.com/gsoultan/mimir-server-sdk"
)

// TestDaysOffSettings checks that days off reach the settings a forecast
// over time and a visit plan send.
func TestDaysOffSettings(t *testing.T) {
	ts := &mimirsdk.TrainingSettings{
		DaysOff: []*mimirsdk.DayOff{
			{Date: "2026-12-25", Name: "Christmas"},
			{Date: "2026-12-31", EndDate: "2027-01-01", Name: "New Year"},
		},
		DaysOffCsv: []byte("date,end_date,name\n2027-03-20,2027-03-21,Lebaran\n"),
	}
	if got := len(ts.GetDaysOff()); got != 2 {
		t.Fatalf("training days off = %d, want 2", got)
	}
	if got := ts.GetDaysOff()[1].GetEndDate(); got != "2027-01-01" {
		t.Fatalf("end date = %q", got)
	}

	vs := &mimirsdk.VisitPlanSettings{
		DaysOffFrom:  mimirsdk.DaysOffFromQuery,
		DaysOffQuery: "SELECT date, end_date, salesperson_id, name FROM leave",
	}
	if vs.GetDaysOffFrom() != "query" || vs.GetDaysOffQuery() == "" {
		t.Fatalf("visit plan days off not set: %v", vs)
	}

	a := &mimirsdk.Architecture{DaysOff: true}
	if !a.GetDaysOff() {
		t.Fatal("architecture days_off flag not readable")
	}
}
