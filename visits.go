package mimirsdk

import (
	"context"
	"fmt"
	"io"
	"iter"
	"net/url"
	"strings"
	"time"

	mimirv1 "github.com/gsoultan/mimir-server/gen/mimir/v1"
	"github.com/gsoultan/mimir-server/gen/mimir/v1/mimirv1connect"
)

// visitPlanVisitsPath is where a plan's visits download from, with %s for
// its id.
const visitPlanVisitsPath = "/api/visit-plans/%s/visits.csv"

// VisitService plans salespeople's visits: which customers each one sees
// on which day, in what order, and when they arrive.
//
// Plan routes stops you send with priorities you already have, at once.
// A saved visit plan does more: it asks a model how likely each customer
// is to order in the coming days, leaves out customers visited lately,
// and plans each salesperson's days in the background, once or every
// morning. Salesperson reads one salesperson's days, which is what a
// salesperson's app needs.
type VisitService struct {
	raw mimirv1connect.VisitServiceClient
	dl  *downloader
}

// Plan plans routes for the stops and salespeople in req and returns
// them; nothing is saved.
func (s *VisitService) Plan(ctx context.Context, req *PlanVisitsRequest) (*PlanVisitsResponse, error) {
	return call(ctx, mimirv1connect.VisitServicePlanVisitsProcedure, s.raw.PlanVisits, req)
}

// Simulate makes a plan from settings now and returns all of it, saving
// nothing: to try settings before saving them. It takes up to 20,000
// customers and 100 salespeople.
func (s *VisitService) Simulate(ctx context.Context, settings *VisitPlanSettings) (*SimulateVisitPlanResponse, error) {
	return call(ctx, mimirv1connect.VisitServiceSimulateVisitPlanProcedure, s.raw.SimulateVisitPlan, &mimirv1.SimulateVisitPlanRequest{Settings: settings})
}

// Create saves a plan and queues it; Wait follows it to the end. Set
// RepeatSeconds or Schedule on req to make it again with fresh rows, for
// customers from a database.
func (s *VisitService) Create(ctx context.Context, req *CreateVisitPlanRequest) (*VisitPlan, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceCreateVisitPlanProcedure, s.raw.CreateVisitPlan, req)
	return res.GetPlan(), err
}

// PlanCSV saves and queues a plan of a customers CSV (with customer_id,
// latitude, longitude and salesperson_id) for the salespeople given, days
// ahead from today in timeZone, such as "Asia/Jakarta". modelID ranks the
// customers; empty ranks them by their priority column. An empty name
// lets the server choose one.
func (s *VisitService) PlanCSV(ctx context.Context, name, modelID string, customers []byte, salespeople []*Salesperson, days int, timeZone string) (*VisitPlan, error) {
	return s.Create(ctx, &mimirv1.CreateVisitPlanRequest{Name: name, Settings: &mimirv1.VisitPlanSettings{
		ModelId: modelID, CustomersCsv: customers, Salespeople: salespeople, Days: int32(days), TimeZone: timeZone,
	}})
}

// List returns every saved plan the caller may see.
func (s *VisitService) List(ctx context.Context) ([]*VisitPlan, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceListVisitPlansProcedure, s.raw.ListVisitPlans, nil)
	return res.GetPlans(), err
}

// Get returns a plan and the summary of its last run.
func (s *VisitService) Get(ctx context.Context, id string) (*VisitPlan, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceGetVisitPlanProcedure, s.raw.GetVisitPlan, &mimirv1.GetVisitPlanRequest{Id: id})
	return res.GetPlan(), err
}

// SalespeopleOptions narrow and order a plan's salespeople.
type SalespeopleOptions struct {
	// Area keeps only that area's salespeople; Search finds them by id,
	// name or area; NeedLook keeps only those that need a look.
	Area, Search string
	NeedLook     bool
	// Order is "name" (the default), "covered" (least first), "visits"
	// (most first) or "left" (most likely customers left over first).
	Order string
	// PageSize is up to 200; 0 means 50.
	PageSize int
}

// SalespeoplePage returns one page of a plan's salespeople from its last
// run, starting offset in, and how many match in all.
func (s *VisitService) SalespeoplePage(ctx context.Context, planID string, opts SalespeopleOptions, offset int) ([]*PlanSalesperson, int, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceListPlanSalespeopleProcedure, s.raw.ListPlanSalespeople, &mimirv1.ListPlanSalespeopleRequest{
		PlanId: planID, Area: opts.Area, Search: opts.Search, NeedLook: opts.NeedLook, Order: opts.Order,
		PageSize: int32(opts.PageSize), Offset: int32(offset),
	})
	return res.GetSalespeople(), int(res.GetTotal()), err
}

// Salespeople walks every one of a plan's salespeople that opts keep,
// fetching the next page only when the loop gets there.
func (s *VisitService) Salespeople(ctx context.Context, planID string, opts SalespeopleOptions) iter.Seq2[*PlanSalesperson, error] {
	return func(yield func(*PlanSalesperson, error) bool) {
		offset := 0
		for {
			page, total, err := s.SalespeoplePage(ctx, planID, opts, offset)
			if err != nil {
				yield(nil, err)
				return
			}
			for _, sp := range page {
				if !yield(sp, nil) {
					return
				}
			}
			offset += len(page)
			if len(page) == 0 || offset >= total {
				return
			}
		}
	}
}

// Salesperson returns one salesperson's days of visits from a plan's last
// run, and the likely customers that didn't fit.
func (s *VisitService) Salesperson(ctx context.Context, planID, salespersonID string) (*GetSalespersonPlanResponse, error) {
	return call(ctx, mimirv1connect.VisitServiceGetSalespersonPlanProcedure, s.raw.GetSalespersonPlan, &mimirv1.GetSalespersonPlanRequest{PlanId: planID, SalespersonId: salespersonID})
}

// Latest returns a salesperson's days from the newest plan of the
// caller's team that has them, so a salesperson's app needs only their
// own id.
func (s *VisitService) Latest(ctx context.Context, salespersonID string) (*GetSalespersonPlanResponse, error) {
	return s.Salesperson(ctx, "", salespersonID)
}

// Run makes a finished, failed or cancelled plan again now, with fresh
// rows.
func (s *VisitService) Run(ctx context.Context, id string) (*VisitPlan, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceRunVisitPlanProcedure, s.raw.RunVisitPlan, &mimirv1.RunVisitPlanRequest{Id: id})
	return res.GetPlan(), err
}

// Cancel stops a queued or running plan.
func (s *VisitService) Cancel(ctx context.Context, id string) (*VisitPlan, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceCancelVisitPlanProcedure, s.raw.CancelVisitPlan, &mimirv1.CancelVisitPlanRequest{Id: id})
	return res.GetPlan(), err
}

// SetRepeat makes a plan again every so often, from an hour to 30 days;
// 0 stops it.
func (s *VisitService) SetRepeat(ctx context.Context, id string, every time.Duration) (*VisitPlan, error) {
	res, err := call(ctx, mimirv1connect.VisitServiceSetVisitPlanRepeatProcedure, s.raw.SetVisitPlanRepeat, &mimirv1.SetVisitPlanRepeatRequest{Id: id, RepeatSeconds: int64(every / time.Second)})
	return res.GetPlan(), err
}

// SetSchedule makes a plan again at a time of day on chosen weekdays, in
// the plan's time zone: at is the time after midnight, such as 6 *
// time.Hour, and weekdays are 0 (Sunday) to 6 (Saturday); none is every
// day.
func (s *VisitService) SetSchedule(ctx context.Context, id string, at time.Duration, weekdays ...int) (*VisitPlan, error) {
	sc := &mimirv1.PlanSchedule{AtMinute: int32(at / time.Minute)}
	for _, d := range weekdays {
		sc.Weekdays = append(sc.Weekdays, int32(d))
	}
	res, err := call(ctx, mimirv1connect.VisitServiceSetVisitPlanRepeatProcedure, s.raw.SetVisitPlanRepeat, &mimirv1.SetVisitPlanRepeatRequest{Id: id, Schedule: sc})
	return res.GetPlan(), err
}

// Delete removes a plan and its routes.
func (s *VisitService) Delete(ctx context.Context, id string) error {
	_, err := call(ctx, mimirv1connect.VisitServiceDeleteVisitPlanProcedure, s.raw.DeleteVisitPlan, &mimirv1.DeleteVisitPlanRequest{Id: id})
	return err
}

// VisitPlanWaitOptions change how Wait follows a plan.
type VisitPlanWaitOptions struct {
	// Interval is how often to look; 0 means 2 seconds.
	Interval time.Duration
	// OnProgress, when set, sees the plan each time Wait looks.
	OnProgress func(*VisitPlan)
}

// Wait follows a plan until it succeeds, fails or is cancelled, and
// returns it as it ended. One that fails or is cancelled returns a
// *VisitPlanError along with it. Bound the wait with ctx.
func (s *VisitService) Wait(ctx context.Context, id string, opts VisitPlanWaitOptions) (*VisitPlan, error) {
	interval := opts.Interval
	if interval <= 0 {
		interval = 2 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		p, err := s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if opts.OnProgress != nil {
			opts.OnProgress(p)
		}
		switch p.GetStatus() {
		case JobStatusSucceeded:
			return p, nil
		case JobStatusFailed, JobStatusCancelled:
			return p, &VisitPlanError{Plan: p}
		}
		select {
		case <-ctx.Done():
			return p, ctx.Err()
		case <-t.C:
		}
	}
}

// Download writes a plan's visits from its last run to w as a CSV: one
// row per visit, by salesperson, day and order, with arrival times. It
// returns how many bytes it wrote.
func (s *VisitService) Download(ctx context.Context, id string, w io.Writer) (int64, error) {
	return s.dl.get(ctx, fmt.Sprintf(visitPlanVisitsPath, url.PathEscape(id)), "download visits", w)
}

// VisitPlanError is what Wait returns for a plan that failed or was
// cancelled.
type VisitPlanError struct {
	Plan *VisitPlan
}

func (e *VisitPlanError) Error() string {
	status := strings.ToLower(strings.TrimPrefix(e.Plan.GetStatus().String(), "JOB_STATUS_"))
	if msg := e.Plan.GetError(); msg != "" {
		return fmt.Sprintf("mimirsdk: visit plan %s %s: %s", e.Plan.GetId(), status, msg)
	}
	return fmt.Sprintf("mimirsdk: visit plan %s %s", e.Plan.GetId(), status)
}
