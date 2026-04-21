package mfapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"mf-analytics/internal/model"
)

const BaseURL = "https://api.mfapi.in/mf"

type RateLimiter interface {
	Wait(ctx context.Context) error
}

type Client struct {
	httpClient *http.Client
	limiter    RateLimiter
}

func NewClient(limiter RateLimiter) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		limiter:    limiter,
	}
}

type apiNAVEntry struct {
	Date string  `json:"date"`
	NAV  string  `json:"nav"`
}

type apiResponse struct {
	Meta struct {
		FundHouse      string `json:"fund_house"`
		SchemeType     string `json:"scheme_type"`
		SchemeCategory string `json:"scheme_category"`
		SchemeCode     int    `json:"scheme_code"`
		SchemeName     string `json:"scheme_name"`
	} `json:"meta"`
	Data []apiNAVEntry `json:"data"`
	Status string      `json:"status"`
}

type apiFundShort struct {
	SchemeCode int    `json:"schemeCode"`
	SchemeName string `json:"schemeName"`
}

func (c *Client) GetAllFunds(ctx context.Context) ([]model.Fund, error) {
	if c.limiter != nil {
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, err
		}
	}

	resp, err := c.httpClient.Get(BaseURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var shortFunds []apiFundShort
	if err := json.NewDecoder(resp.Body).Decode(&shortFunds); err != nil {
		return nil, err
	}

	funds := make([]model.Fund, len(shortFunds))
	for i, f := range shortFunds {
		funds[i] = model.Fund{
			SchemeCode: f.SchemeCode,
			SchemeName: f.SchemeName,
		}
	}
	return funds, nil
}

func (c *Client) GetFundDetails(ctx context.Context, code int) (*model.Fund, []model.NAVEntry, error) {
	if c.limiter != nil {
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, nil, err
		}
	}

	url := fmt.Sprintf("%s/%d", BaseURL, code)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, nil, err
	}

	fund := &model.Fund{
		SchemeCode:     apiResp.Meta.SchemeCode,
		SchemeName:     apiResp.Meta.SchemeName,
		SchemeCategory: apiResp.Meta.SchemeCategory,
		SchemeType:     apiResp.Meta.SchemeType,
		AMC:            apiResp.Meta.FundHouse,
		LastUpdated:    time.Now(),
	}

	navEntries := make([]model.NAVEntry, 0, len(apiResp.Data))
	for _, d := range apiResp.Data {
		nav, err := strconv.ParseFloat(d.NAV, 64)
		if err != nil {
			continue
		}
		date, err := time.Parse("02-01-2006", d.Date)
		if err != nil {
			continue
		}
		navEntries = append(navEntries, model.NAVEntry{
			SchemeCode: fund.SchemeCode,
			Date:       date,
			NAV:        nav,
		})
	}

	return fund, navEntries, nil
}
