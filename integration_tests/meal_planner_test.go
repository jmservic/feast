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
		kind       dto.MealPlannerItemKind
		params     map[dto.UserMealPlannerItemKeys]any
		statusCode int
	}{
		{
			testName: "successfully create Ingredient kind meal planner item",
			kind:     dto.IngredientKind,
			params: map[dto.UserMealPlannerItemKeys]any{
				dto.UserMealPlannerItemIngredientId:   ingredient.Id,
				dto.UserMealPlannerItemDate:           time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.UserMealPlannerItemCategory:       dto.Lunch,
				dto.UserMealPlannerItemAmount:         decimal.NewFromInt(2),
				dto.UserMealPlannerItemServingsName:   ingredient.Servings[0].Name,
				dto.UserMealPlannerItemServingsAmount: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusCreated,
		},
		{
			testName: "successfully create meal plan kind meal planner item",
			kind:     dto.MealPlanKind,
			params: map[dto.UserMealPlannerItemKeys]any{
				dto.UserMealPlannerItemMealPlanId:        mealPlan.Id,
				dto.UserMealPlannerItemMealPlanStartDate: time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
			},
			statusCode: http.StatusCreated,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {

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
