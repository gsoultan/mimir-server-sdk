package mimirsdk_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	mimirv1 "github.com/gsoultan/mimir-server/gen/mimir/v1"

	mimirsdk "github.com/gsoultan/mimir-server-sdk"
)

func (f *fake) GetVisitPlan(_ context.Context, req *connect.Request[mimirv1.GetVisitPlanRequest]) (*connect.Response[mimirv1.GetVisitPlanResponse], error) {
	n := f.record(req.Header())
	res, err := f.getPlan(n)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (f *fake) ListPlanSalespeople(_ context.Context, req *connect.Request[mimirv1.ListPlanSalespeopleRequest]) (*connect.Response[mimirv1.ListPlanSalespeopleResponse], error) {
	f.record(req.Header())
	res, err := f.planPeople(req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (f *fake) GetSalespersonPlan(_ context.Context, req *connect.Request[mimirv1.GetSalespersonPlanRequest]) (*connect.Response[mimirv1.GetSalespersonPlanResponse], error) {
	f.record(req.Header())
	res, err := f.salesperson(req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (f *fake) SetVisitPlanRepeat(_ context.Context, req *connect.Request[mimirv1.SetVisitPlanRepeatRequest]) (*connect.Response[mimirv1.SetVisitPlanRepeatResponse], error) {
	f.record(req.Header())
	res, err := f.setRepeat(req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func TestVisitPlanWaitAndDownload(t *testing.T) {
	f := &fake{
		getPlan: func(n int) (*mimirv1.GetVisitPlanResponse, error) {
			if n == 1 {
				return &mimirv1.GetVisitPlanResponse{Plan: &mimirv1.VisitPlan{Id: "p1", Status: mimirv1.JobStatus_JOB_STATUS_RUNNING}}, nil
			}
			return &mimirv1.GetVisitPlanResponse{Plan: &mimirv1.VisitPlan{Id: "p1", Status: mimirv1.JobStatus_JOB_STATUS_SUCCEEDED, Visits: 12}}, nil
		},
		visitsCSV: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+testKey || r.PathValue("id") != "p1" {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"code":"not_found","message":"There is no visit plan p2."}`))
				return
			}
			w.Write([]byte("salesperson_id,salesperson,area,date,day,order,customer_id\nS-01,Andi,North,2026-11-30,1,1,C-0001\n"))
		}),
	}
	c := start(t, f)
	seen := 0
	p, err := c.Visits.Wait(context.Background(), "p1", mimirsdk.VisitPlanWaitOptions{Interval: time.Millisecond, OnProgress: func(*mimirsdk.VisitPlan) { seen++ }})
	if err != nil || p.GetVisits() != 12 || seen != 2 {
		t.Fatalf("plan %v, %v, looked %d times", p, err, seen)
	}
	var b strings.Builder
	if _, err := c.Visits.Download(context.Background(), "p1", &b); err != nil || !strings.Contains(b.String(), "S-01,Andi") {
		t.Fatalf("download %q, %v", b.String(), err)
	}
	_, err = c.Visits.Download(context.Background(), "p2", &b)
	var e *mimirsdk.Error
	if !errors.As(err, &e) || e.Message != "There is no visit plan p2." {
		t.Fatalf("download error %v", err)
	}
}

func TestVisitPlanWaitReportsAFailure(t *testing.T) {
	f := &fake{getPlan: func(int) (*mimirv1.GetVisitPlanResponse, error) {
		return &mimirv1.GetVisitPlanResponse{Plan: &mimirv1.VisitPlan{Id: "p1", Status: mimirv1.JobStatus_JOB_STATUS_FAILED, Error: "No customer's salesperson_id matches a salesperson."}}, nil
	}}
	c := start(t, f)
	_, err := c.Visits.Wait(context.Background(), "p1", mimirsdk.VisitPlanWaitOptions{Interval: time.Millisecond})
	var ve *mimirsdk.VisitPlanError
	if !errors.As(err, &ve) || !strings.Contains(err.Error(), "visit plan p1 failed: No customer's") {
		t.Fatalf("wait error %v", err)
	}
}

func TestVisitPlanSalespeopleAndLatest(t *testing.T) {
	all := []string{"S-01", "S-02", "S-03", "S-04", "S-05"}
	f := &fake{
		planPeople: func(req *mimirv1.ListPlanSalespeopleRequest) (*mimirv1.ListPlanSalespeopleResponse, error) {
			if req.GetPlanId() != "p1" || req.GetArea() != "North" || req.GetPageSize() != 2 {
				return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("bad ask"))
			}
			res := &mimirv1.ListPlanSalespeopleResponse{Total: int32(len(all))}
			for _, id := range all[req.GetOffset():min(int(req.GetOffset())+2, len(all))] {
				res.Salespeople = append(res.Salespeople, &mimirv1.PlanSalesperson{Id: id})
			}
			return res, nil
		},
		salesperson: func(req *mimirv1.GetSalespersonPlanRequest) (*mimirv1.GetSalespersonPlanResponse, error) {
			plan := req.GetPlanId()
			if plan == "" {
				plan = "newest"
			}
			return &mimirv1.GetSalespersonPlanResponse{Plan: &mimirv1.VisitPlan{Id: plan}, Salesperson: &mimirv1.SalespersonPlan{Salesperson: &mimirv1.PlanSalesperson{Id: req.GetSalespersonId()}}}, nil
		},
		setRepeat: func(req *mimirv1.SetVisitPlanRepeatRequest) (*mimirv1.SetVisitPlanRepeatResponse, error) {
			sc := req.GetSchedule()
			if sc.GetAtMinute() != 360 || len(sc.GetWeekdays()) != 2 || req.GetRepeatSeconds() != 0 {
				return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("bad schedule"))
			}
			return &mimirv1.SetVisitPlanRepeatResponse{Plan: &mimirv1.VisitPlan{Id: req.GetId(), Schedule: sc}}, nil
		},
	}
	c := start(t, f)
	ctx := context.Background()

	var got []string
	for sp, err := range c.Visits.Salespeople(ctx, "p1", mimirsdk.SalespeopleOptions{Area: "North", PageSize: 2}) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, sp.GetId())
	}
	if strings.Join(got, ",") != strings.Join(all, ",") {
		t.Fatalf("salespeople %v", got)
	}

	latest, err := c.Visits.Latest(ctx, "S-01")
	if err != nil || latest.GetPlan().GetId() != "newest" || latest.GetSalesperson().GetSalesperson().GetId() != "S-01" {
		t.Fatalf("latest %v, %v", latest, err)
	}
	one, err := c.Visits.Salesperson(ctx, "p1", "S-02")
	if err != nil || one.GetPlan().GetId() != "p1" {
		t.Fatalf("salesperson %v, %v", one, err)
	}

	p, err := c.Visits.SetSchedule(ctx, "p1", 6*time.Hour, 1, 2)
	if err != nil || p.GetSchedule().GetAtMinute() != 360 {
		t.Fatalf("schedule %v, %v", p, err)
	}
}
