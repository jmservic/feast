package dto

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/jmservic/feast/integration_tests/constants"
	"github.com/jmservic/feast/integration_tests/helpers"
	"net/http"
)

func (c Client) CreateMealPlan(token string, params map[MealPlanKeys]any) *http.Response {
	body := helpers.CreateJSONReader(params, c.t)

	req, err := http.NewRequest(http.MethodPost, c.feastUrl+constants.MealPlansPath, body)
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

func (c Client) GetMealPlan(token string, id uuid.UUID) *http.Response {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf(c.feastUrl+constants.MealPlansIdPath, id), nil)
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

func (c Client) GetMealPlans(token string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, c.feastUrl+constants.MealPlansPath, nil)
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

func (c Client) UpdateMealPlan(token string, id uuid.UUID, updates map[string]any) *http.Response {
	body := helpers.CreateJSONReader(updates, c.t)
	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf(c.feastUrl+constants.MealPlansIdPath, id), body)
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

func (c Client) DeleteMealPlan(token string, id uuid.UUID) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf(c.feastUrl+constants.MealPlansIdPath, id), nil)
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
