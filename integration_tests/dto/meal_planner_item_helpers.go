package dto

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/jmservic/feast/integration_tests/constants"
	"github.com/jmservic/feast/integration_tests/helpers"
	"time"
	//"io"
	"net/http"
	"net/url"
)

func (c Client) CreateMealPlannerItem(token string, kind MealPlannerItemType, params map[MealPlannerItemKeys]any) *http.Response {
	body := helpers.CreateJSONReader(params, c.t)
	req, err := http.NewRequest(http.MethodPost, c.feastUrl+constants.MealPlannersPath, body)
	if err != nil {
		c.t.Fatalf("Error occurred when creating the get request: %v", err)
	}

	query := req.URL.Query()
	query.Add(string(MealPlannerItemKind), string(kind))
	req.URL.RawQuery = query.Encode()

	req.Header.Add("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("Unexpected error: %v", err)
	}

	return res
}

func (c Client) GetMealPlannerItem(token string, id uuid.UUID) *http.Response {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf(c.feastUrl+constants.MealPlannersIdPath, id), nil)
	if err != nil {
		c.t.Fatalf("Error occurred when creating the get request: %v", err)
	}

	req.Header.Add("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("Unexpected error: %v", err)
	}

	return res
}

func (c Client) GetMealPlannerItems(token string, startTime, endTime *time.Time) *http.Response {
	req, err := http.NewRequest(http.MethodGet, c.feastUrl+constants.MealPlannersPath, nil)
	if err != nil {
		c.t.Fatalf("Error occurred when creating the get request: %v", err)
	}

	queryParams := url.Values{}
	if startTime != nil {
		queryParams.Add("start", startTime.Format(time.DateOnly))
	}
	if endTime != nil {
		queryParams.Add("end", endTime.Format(time.DateOnly))
	}

	req.URL.RawQuery = queryParams.Encode()
	req.Header.Add("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("Unexpected error: %v", err)
	}

	return res
}

func (c Client) UpdateMealPlannerItem(token string, id uuid.UUID, updates map[string]any) *http.Response {
	body := helpers.CreateJSONReader(updates, c.t)
	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf(c.feastUrl+constants.MealPlannersIdPath, id), body)
	if err != nil {
		c.t.Fatalf("Error occurred when creating the get request: %v", err)
	}

	req.Header.Add("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("Unexpected error: %v", err)
	}

	return res
}

func (c Client) DeleteMealPlannerItem(token string, id uuid.UUID) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf(c.feastUrl+constants.MealPlannersIdPath, id), nil)
	if err != nil {
		c.t.Fatalf("Error occurred when creating the get request: %v", err)
	}

	req.Header.Add("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("Unexpected error: %v", err)
	}

	return res
}
