package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Constantine-Ka/adsvkcom/client"
	"github.com/Constantine-Ka/adsvkcom/types"
)

func TestStatisticsV2Request(t *testing.T) {
	var gotPath, gotDateFrom, gotMetrics string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotDateFrom = r.URL.Query().Get("date_from")
		gotMetrics = r.URL.Query().Get("metrics")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":8372481,"rows":[{"date":"2017-10-30","base":{"shows":75881,"clicks":270,"goals":0,"spent":"23328.92","cpm":"307.44","cpc":"86.4","cpa":"0","ctr":0.355,"cr":0}}]}]}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	resp, err := c.GetAdGroupStatistics(context.Background(), types.AdGroupStatisticsRequest{
		StatisticsRequest: types.StatisticsRequest{
			DateFrom: "2026-05-01",
			DateTo:   "2026-05-24",
			Metrics:  "all",
		},
	})
	if err != nil {
		t.Fatalf("GetAdGroupStatistics: %v", err)
	}
	if gotPath != "/api/v2/statistics/ad_groups/day.json" {
		t.Errorf("path = %q", gotPath)
	}
	if gotDateFrom != "2026-05-01" {
		t.Errorf("date_from = %q", gotDateFrom)
	}
	if gotMetrics != "all" {
		t.Errorf("metrics = %q", gotMetrics)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != 8372481 {
		t.Errorf("items: %+v", resp.Items)
	}
}

func TestStatisticsResponseDecode(t *testing.T) {
	const fixture = `{
		"items": [{
			"id": 8372481,
			"rows": [{
				"date": "2017-10-30",
				"base": {
					"shows": 75881,
					"clicks": 270,
					"goals": 0,
					"spent": "23328.92",
					"cpm": "307.44",
					"cpc": "86.4",
					"cpa": "0",
					"ctr": 0.355820297571197,
					"cr": 0
				}
			}]
		}]
	}`
	var resp types.StatisticsResponse
	if err := json.Unmarshal([]byte(fixture), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Items[0].Rows[0].Base == nil {
		t.Fatal("base metrics nil")
	}
	if resp.Items[0].Rows[0].Base.Shows != 75881 {
		t.Errorf("shows = %d", resp.Items[0].Rows[0].Base.Shows)
	}
}

func TestGetStatisticsV2Path(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	_, err := c.GetStatisticsV2(context.Background(), types.StatObjectBanners, types.StatPeriodSummary, types.StatisticsRequest{
		IDs:     []int64{1, 2},
		Metrics: "base",
	})
	if err != nil {
		t.Fatalf("GetStatisticsV2: %v", err)
	}
	if gotPath != "/api/v2/statistics/banners/summary.json" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestGetFastStat(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":{}}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	_, err := c.GetFastStat(context.Background(), types.StatObjectCampaigns, types.FastStatRequest{IDs: []int64{100}})
	if err != nil {
		t.Fatalf("GetFastStat: %v", err)
	}
	if gotPath != "/api/v2/statistics/faststat/campaigns.json" {
		t.Errorf("path = %q", gotPath)
	}
}
