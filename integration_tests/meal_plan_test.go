package integration

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jmservic/feast/integration_tests/dto"
	"github.com/jmservic/feast/integration_tests/helpers"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestMealPlanCreate(t *testing.T) {
	helpers.LoadDotEnv()

	member := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	feastUrl := helpers.GetFeastURL()
	t.Cleanup(func() { helpers.ResetDatabase(feastUrl) })
	client := dto.NewClient(t, feastUrl)

	res := client.CreateUser(member.name, member.email, member.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(member.email, member.password)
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
	//ingredient.Servings[0].Name = "1334"

	//Success case with multiple days and different categories
	//Failure cases: empty name, nonexistent ingredient id, bad day int (negative), bad category, bad amount, servings name and servings amount.
	testCases := []struct {
		testName   string
		params     map[dto.MealPlanKeys]any
		statusCode int
	}{
		{
			testName: "Successfully create a meal plan",
			params: map[dto.MealPlanKeys]any{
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
			},
			statusCode: http.StatusCreated,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			res := client.CreateMealPlan(token, testCase.params)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("Expected create meal plan to return %d, received %d", testCase.statusCode, res.StatusCode)
			}

			if testCase.statusCode == http.StatusCreated {
				sut := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)
				expected := dto.MealPlan{
					Id:          sut.Id,
					Name:        testCase.params[dto.MealPlanName].(string),
					Description: testCase.params[dto.MealPlanDescription].(string),
					UserId:      loginResponse.Id,
				}

				itemsProps := testCase.params[dto.MealPlanItems].([]map[dto.MealPlanItemKeys]any)

				items := make([]dto.MealPlanItem, 0, len(itemsProps))
				for _, itemProps := range itemsProps {
					amount, _ := helpers.CreateDecimal(itemProps[dto.MealPlanItemAmount])
					servingsAmount, _ := helpers.CreateDecimal(itemProps[dto.MealPlanItemServingsAmount])
					items = append(items, dto.MealPlanItem{
						Name:           ingredient.Name,
						Day:            itemProps[dto.MealPlanItemDay].(int),
						Category:       itemProps[dto.MealPlanItemCategory].(dto.Category),
						Fats:           ingredient.Fats.Normalize(),
						Carbohydrates:  ingredient.Carbohydrates.Normalize(),
						Protein:        ingredient.Protein.Normalize(),
						Calories:       ingredient.Calories.Normalize(),
						UnitType:       ingredient.UnitType,
						Brand:          ingredient.Brand,
						IngredientId:   ingredient.Id,
						Amount:         amount,
						ServingsName:   itemProps[dto.MealPlanItemServingsName].(string),
						ServingsAmount: servingsAmount,
						MealPlanId:     sut.Id,
					})
				}
				expected.Items = items

				for index, item := range sut.Items {
					normalizedItem := item.Normalize()
					normalizedItem.Id = uuid.Nil
					sut.Items[index] = normalizedItem
				}

				assert.Equal(t, expected, sut)
			} else {
				res.Body.Close()

			}
		})
	}

}
