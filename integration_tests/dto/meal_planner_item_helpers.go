package dto

import (
	"github.com/jmservic/feast/integration_tests/constants"
	"github.com/jmservic/feast/integration_tests/helpers"
	//"io"
	"net/http"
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
