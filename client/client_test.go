package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Constantine-Ka/adsvkcom/client"
	"github.com/Constantine-Ka/adsvkcom/types"
)

func TestClientAuthorizationHeader(t *testing.T) {
	const token = "test-token-123"
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"test"}`))
	}))
	defer srv.Close()

	c := client.New(token, client.WithBaseURL(srv.URL))
	_, err := c.GetAdPlan(context.Background(), 1, types.GetAdPlanParams{})
	if err != nil {
		t.Fatalf("GetAdPlan: %v", err)
	}
	if gotAuth != "Bearer "+token {
		t.Errorf("Authorization = %q, want Bearer %q", gotAuth, token)
	}
}

func TestAPIErrorParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"validation_failed","message":"Validation failed","fields":{"name":{"code":"required","message":"Field is required"}}}}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	_, err := c.GetAdPlan(context.Background(), 1, types.GetAdPlanParams{})
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*client.APIError)
	if !ok {
		t.Fatalf("expected *client.APIError, got %T", err)
	}
	if apiErr.Code != "validation_failed" {
		t.Errorf("Code = %q", apiErr.Code)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("StatusCode = %d", apiErr.StatusCode)
	}
	if apiErr.Fields["name"].Code != "required" {
		t.Errorf("field error code = %q", apiErr.Fields["name"].Code)
	}
}

func TestResolveURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/urls/" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("url") != "https://vk.com/vk" {
			t.Errorf("url param = %q", r.URL.Query().Get("url"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":61732652,"url_types":["vk_group"],"url_object_id":"22822305","counters":[],"preview_link":null,"applink":null,"has_bad_landing":false,"has_nonhts_redirects":false,"has_mobile_app":false,"mobile_app_type":null,"has_goals":false,"has_postback_trackers":false,"postback_trackers":[]}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	info, err := c.ResolveURL(context.Background(), "https://vk.com/vk")
	if err != nil {
		t.Fatalf("ResolveURL: %v", err)
	}
	if info.ID != 61732652 {
		t.Errorf("ID = %d", info.ID)
	}
	if info.URLObjectID != "22822305" {
		t.Errorf("URLObjectID = %q", info.URLObjectID)
	}
}

func TestListAdPlansDecode(t *testing.T) {
	const fixture = `{"count":3,"offset":0,"items":[{"id":6617841,"name":"New campaign 2022-07-15 17:53"},{"id":6711647,"name":"New campaign 2022-08-16 19:49"},{"id":6711665,"name":"New campaign 2022-08-16 19:51"}]}`
	var resp types.ListResponse[types.AdPlan]
	if err := json.Unmarshal([]byte(fixture), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Count != 3 || len(resp.Items) != 3 {
		t.Fatalf("count/items mismatch: %+v", resp)
	}
	if resp.Items[0].Name != "New campaign 2022-07-15 17:53" {
		t.Errorf("name = %q", resp.Items[0].Name)
	}
}

func TestListAdPlansFilters(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"offset":0,"items":[]}`))
	}))
	defer srv.Close()

	c := client.New("token", client.WithBaseURL(srv.URL))
	_, err := c.ListAdPlans(context.Background(), types.ListAdPlansParams{
		ListParams: types.ListParams{Limit: 10, Offset: 5, Sorting: "-id"},
		IDs:        []int64{6617841, 6711647},
		Status:     "active",
	})
	if err != nil {
		t.Fatalf("ListAdPlans: %v", err)
	}
	q, err := url.ParseQuery(gotQuery)
	if err != nil {
		t.Fatalf("parse query: %v", err)
	}
	if q.Get("limit") != "10" {
		t.Errorf("limit = %q", q.Get("limit"))
	}
	if q.Get("_id__in") != "6617841,6711647" {
		t.Errorf("_id__in = %q", q.Get("_id__in"))
	}
	if q.Get("_status") != "active" {
		t.Errorf("_status = %q", q.Get("_status"))
	}
}
