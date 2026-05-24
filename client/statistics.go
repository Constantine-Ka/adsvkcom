package client

import (
	"context"
	"fmt"
	"net/url"

	"github.com/Constantine-Ka/adsvkcom/types"
)

func (c *Client) GetStatisticsV2(ctx context.Context, object types.StatObjectType, period types.StatPeriod, req types.StatisticsRequest) (*types.StatisticsResponse, error) {
	path := fmt.Sprintf("/api/v2/statistics/%s/%s.json", object, period)
	q := url.Values{}
	req.ApplyBase(q)
	var resp types.StatisticsResponse
	if err := c.doGet(ctx, path, q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetStatisticsV3(ctx context.Context, object types.StatObjectType, req types.StatisticsV3Request) (*types.StatisticsV3Response, error) {
	path := fmt.Sprintf("/api/v3/statistics/%s/day.json", object)
	var resp types.StatisticsV3Response
	if err := c.doGet(ctx, path, req.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetAdPlanStatisticsV3(ctx context.Context, req types.StatisticsV3Request) (*types.StatisticsV3Response, error) {
	var resp types.StatisticsV3Response
	if err := c.doGet(ctx, "/api/v3/statistics/ad_plans/day.json", req.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetAdGroupStatistics(ctx context.Context, req types.AdGroupStatisticsRequest) (*types.StatisticsResponse, error) {
	q := url.Values{}
	req.StatisticsRequest.ApplyBase(q)
	var resp types.StatisticsResponse
	if err := c.doGet(ctx, "/api/v2/statistics/ad_groups/day.json", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetGoalsStatistics(ctx context.Context, object types.StatObjectType, req types.StatisticsRequest) (*types.StatisticsResponse, error) {
	path := fmt.Sprintf("/api/v2/statistics/goals/%s/day.json", object)
	q := url.Values{}
	req.ApplyBase(q)
	var resp types.StatisticsResponse
	if err := c.doGet(ctx, path, q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetInAppStatistics(ctx context.Context, object types.StatObjectType, req types.StatisticsRequest) (*types.StatisticsResponse, error) {
	path := fmt.Sprintf("/api/v2/statistics/inapp/%s/day.json", object)
	q := url.Values{}
	req.ApplyBase(q)
	var resp types.StatisticsResponse
	if err := c.doGet(ctx, path, q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetFastStat(ctx context.Context, object types.StatObjectType, req types.FastStatRequest) (*types.FastStatResponse, error) {
	path := fmt.Sprintf("/api/v2/statistics/faststat/%s.json", object)
	var resp types.FastStatResponse
	if err := c.doGet(ctx, path, req.URLValues(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
