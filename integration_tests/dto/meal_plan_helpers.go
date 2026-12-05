package dto

import (
	"github.com/jmservic/feast/integration_tests/constants"
	"github.com/jmservic/feast/integration_tests/helpers"
	"net/http"
)

func (c Client) CreateMealPlan(token string, params map[MealPlanKeys]any) *http.Response {
	body := helpers.CreateJSONReader(params, c.t)

	req, err := http.NewRequest(http.MethodPost, c.feastUrl+constants.MealPlanPath, body)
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
