package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jmservic/feast/integration_tests/dto"
	"github.com/jmservic/feast/integration_tests/helpers"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestCreateUserMealPlannerItem(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	feastUrl := helpers.GetFeastURL()
	t.Cleanup(func() { helpers.ResetDatabase(feastUrl) })
	client := dto.NewClient(t, feastUrl)

	res := client.CreateUser(user.name, user.email, user.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(user.email, user.password)
	loginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)
	token := loginResponse.Token

	res = client.CreateIngredient(token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Simple Italian Chicken",
		dto.IngredientProtein:  45.1,
		dto.IngredientFats:     13,
		dto.IngredientCarbs:    8.9,
		dto.IngredientCalories: 345,
		dto.IngredientBrand:    "Service Fam",
		dto.IngredientAmount:   1,
		dto.IngredientUnitType: dto.Weight,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "Servings",
				Amount: decimal.NewFromInt(128),
			},
		}})
	ingredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	res = client.CreateMealPlan(token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Chicken Meal Everyday..",
		dto.MealPlanDescription: "Every meal... is Italian chicken",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Breakfast,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Lunch,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         3,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Snacks,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            2,
				dto.MealPlanItemCategory:       dto.Breakfast,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            3,
				dto.MealPlanItemCategory:       dto.Lunch,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            4,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         3,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   ingredient.Id,
				dto.MealPlanItemDay:            6,
				dto.MealPlanItemCategory:       dto.Snacks,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
			},
		},
	})
	mealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	testCases := []struct {
		testName   string
		kind       dto.MealPlannerItemType
		params     map[dto.MealPlannerItemKeys]any
		statusCode int
	}{
		{
			testName: "successfully create Ingredient kind meal planner item",
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:   ingredient.Id,
				dto.MealPlannerItemDate:           time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:       dto.Lunch,
				dto.MealPlannerItemAmount:         decimal.NewFromInt(2),
				dto.MealPlannerItemServingsName:   ingredient.Servings[0].Name,
				dto.MealPlannerItemServingsAmount: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusCreated,
		},
		{
			testName: "successfully create meal plan kind meal planner item",
			kind:     dto.MealPlanKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemMealPlanId:        mealPlan.Id,
				dto.MealPlannerItemMealPlanStartDate: time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
			},
			statusCode: http.StatusCreated,
		},
		{
			testName: "returns bad request when creating an ingredient meal planner item with zero amount",
		},
		{
			testName: "returns bad request when creating an ingredient meal planner item with negative amount",
		},
		{
			testName: "returns bad request when creating an ingredient meal planner item with negative amount in servings",
		},
		{
			testName: "returns bad request when servings name is empty for ingredient meal planner item",
		},
		{
			testName: "returns not found when trying to get non existent ingredient",
		},
		{
			testName: "returns bad request when passing an invalid time for ingredient meal planner item",
		},
		{
			testName: "returns not found whne trying to get a non existent meal plan",
		},
		{
			testName: "returns forbidden when trying to use another user's meal plan",
		},
		{
			testName: "returns bad request when passing an invalid time for meal plan meal planner item",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			res := client.CreateMealPlannerItem(token, testCase.kind, testCase.params)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("Expected create meal planner item to return %d, received %d", testCase.statusCode, res.StatusCode)
			}

		})
	}
}

func TestGetMealPlannerItem(t *testing.T) {

}

func TestGetMealPlannerItems(t *testing.T) {

}

func TestUpdateUserMealPlannerItem(t *testing.T) {

}

func TestDeleteUserMealPlannerItem(t *testing.T) {

}
