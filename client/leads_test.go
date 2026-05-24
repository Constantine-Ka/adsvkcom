package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Constantine-Ka/adsvkcom/client"
	"github.com/Constantine-Ka/adsvkcom/types"
)

func TestListLeadsQueryParams(t *testing.T) {
	createdGTE := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	createdLTE := time.Date(2026, 5, 24, 23, 59, 59, 0, time.UTC)

	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"offset":0,"limit":50,"items":[]}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	_, err := c.ListLeads(context.Background(), types.ListLeadsParams{
		ListParams:   types.ListParams{Limit: 50, Sorting: "created_at,-id"},
		FormIDs:      []string{"form-1", "form-2"},
		AdPlanIDs:    []uint32{6617841},
		AdGroupIDs:   []uint32{6711647},
		BannerIDs:    []uint32{23826937},
		CreatedAtGTE: &createdGTE,
		CreatedAtLTE: &createdLTE,
	})
	if err != nil {
		t.Fatalf("ListLeads: %v", err)
	}

	checks := map[string]string{
		"limit":             "50",
		"sorting":           "created_at,-id",
		"_form_ids__in":     "form-1,form-2",
		"_ad_plan_ids__in":  "6617841",
		"_ad_group_ids__in": "6711647",
		"_banner_ids__in":   "23826937",
		"_created_at__gte":  "2026-05-01 00:00:00",
		"_created_at__lte":  "2026-05-24 23:59:59",
	}
	for key, want := range checks {
		if got.Get(key) != want {
			t.Errorf("%s = %q, want %q", key, got.Get(key), want)
		}
	}
}

func TestListLeadFormsQueryParams(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"offset":0,"items":[]}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	_, err := c.ListLeadForms(context.Background(), types.ListLeadFormsParams{
		ListParams:           types.ListParams{Limit: 20, Sorting: "status,name,-id"},
		AdPlanIDs:            []uint32{6617841, 6711647},
		Query:                "new",
		GetActiveFormAdPlans: true,
	})
	if err != nil {
		t.Fatalf("ListLeadForms: %v", err)
	}

	if got.Get("_ad_plan_ids__in") != "6617841,6711647" {
		t.Errorf("_ad_plan_ids__in = %q", got.Get("_ad_plan_ids__in"))
	}
	if got.Get("q") != "new" {
		t.Errorf("q = %q", got.Get("q"))
	}
	if got.Get("get_active_form_ad_plans") != "1" {
		t.Errorf("get_active_form_ad_plans = %q", got.Get("get_active_form_ad_plans"))
	}
}

func TestLeadDecode(t *testing.T) {
	const fixture = `{
		"id": "2523",
		"form_id": "100",
		"form_name": "Test form",
		"ad_plan_id": 6617841,
		"ad_group_id": 6711647,
		"banner_id": 23826937,
		"created_at": "2022-07-15 17:53:00",
		"contact_info": {
			"first_name": "Ivan",
			"email": "ivan@example.com",
			"phone": "+79001234567"
		},
		"answers": [{
			"block_id": "b1",
			"question_text": "Question?",
			"answer_options": [{"text": "Option A"}],
			"answer_text": ""
		}]
	}`
	var lead types.Lead
	if err := json.Unmarshal([]byte(fixture), &lead); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if lead.ID != "2523" || lead.FormName != "Test form" {
		t.Errorf("unexpected lead: %+v", lead)
	}
}

func TestCollectAll(t *testing.T) {
	pages := [][]types.Lead{
		{{ID: "1"}, {ID: "2"}},
		{{ID: "3"}},
	}
	page := 0
	all, err := client.CollectAll(context.Background(), func(ctx context.Context, offset int) ([]types.Lead, int, error) {
		if page >= len(pages) {
			return nil, 3, nil
		}
		items := pages[page]
		page++
		return items, 3, nil
	})
	if err != nil {
		t.Fatalf("CollectAll: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("got %d items, want 3", len(all))
	}
}
