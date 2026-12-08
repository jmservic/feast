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

	testCases := []struct {
		testName   string
		params     map[dto.MealPlanKeys]any
		statusCode int
	}{
		{
			testName: "Successfully create a meal plan with multiple days and categories.",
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
		{
			testName: "Failed to create a meal plan with an empty name",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "",
				dto.MealPlanDescription: "Empty named meal plan",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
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
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create a meal plan with a nonexistent ingredient id in a meal plan item",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Nonexistent ingredient id!!",
				dto.MealPlanDescription: "Something is missing..",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   uuid.New(),
						dto.MealPlanItemDay:            6,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         1,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with a zero day",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Zero day!!",
				dto.MealPlanDescription: "Zero day!!",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            0,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         1,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with a negative day",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Negative day!!",
				dto.MealPlanDescription: "Negative day!!",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            0,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         1,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with a bad category",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Negative day!!",
				dto.MealPlanDescription: "Negative day!!",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            6,
						dto.MealPlanItemCategory:       -1,
						dto.MealPlanItemAmount:         1,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with zero amount",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Bad Amount",
				dto.MealPlanDescription: "Bad Amount",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            6,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         0,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with negative amount",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Bad Amount",
				dto.MealPlanDescription: "Bad Amount",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            6,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         -1,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with empty servings name",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Bad Servings Name",
				dto.MealPlanDescription: "Bad Servings Name",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            6,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         1,
						dto.MealPlanItemServingsAmount: ingredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "Failed to create meal plan with meal plan item with negative servings amount",
			params: map[dto.MealPlanKeys]any{
				dto.MealPlanName:        "Bad Servings Amount",
				dto.MealPlanDescription: "Bad Servings Amount",
				dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
					{
						dto.MealPlanItemIngredientId:   ingredient.Id,
						dto.MealPlanItemDay:            6,
						dto.MealPlanItemCategory:       dto.Snacks,
						dto.MealPlanItemAmount:         1,
						dto.MealPlanItemServingsName:   ingredient.Servings[0].Name,
						dto.MealPlanItemServingsAmount: -1,
					},
				},
			},
			statusCode: http.StatusBadRequest,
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
				if sut.Id == uuid.Nil {
					t.Fatal("Meal plan's id was nil")
				}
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
					if item.Id == uuid.Nil {
						t.Fatal("An meal plan item's id was nil")
					}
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

func TestGetMealPlan(t *testing.T) {
	helpers.LoadDotEnv()

	member := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherMember := UserInfo{
		name:     "cassidy",
		email:    "casstadon@example.com",
		password: "passw0rd",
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
	memberloginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateUser(otherMember.name, otherMember.email, otherMember.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherMember.email, otherMember.password)
	otherMemberLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	//Create an ingredient for each user
	res = client.CreateIngredient(memberloginResponse.Token, map[dto.IngredientKeys]any{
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
	memberIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	res = client.CreateIngredient(otherMemberLoginResponse.Token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Enriched Long Grain White Rice",
		dto.IngredientCarbs:    decimal.NewFromInt(36),
		dto.IngredientProtein:  decimal.NewFromInt(3),
		dto.IngredientCalories: decimal.NewFromInt(160),
		dto.IngredientBrand:    "Food Lion",
		dto.IngredientAmount:   45,
		dto.IngredientUnitType: dto.Weight,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "grams",
				Amount: decimal.NewFromInt(1),
			},
		},
	})
	otherMemberIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	//Create random meal plans for each user
	res = client.CreateMealPlan(memberloginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Member's first meal plan",
		dto.MealPlanDescription: "This is a random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{
				dto.MealPlanItemIngredientId:   memberIngredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   memberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: memberIngredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   memberIngredient.Id,
				dto.MealPlanItemDay:            3,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   memberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: memberIngredient.Servings[0].Amount,
			},
		},
	})
	memberMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	res = client.CreateMealPlan(otherMemberLoginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Other member's first meal plan!!",
		dto.MealPlanDescription: "This is another random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{

				dto.MealPlanItemIngredientId:   otherMemberIngredient.Id,
				dto.MealPlanItemDay:            2,
				dto.MealPlanItemCategory:       dto.Lunch,
				dto.MealPlanItemAmount:         15,
				dto.MealPlanItemServingsName:   otherMemberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: otherMemberIngredient.Servings[0].Amount,
			},
			{

				dto.MealPlanItemIngredientId:   otherMemberIngredient.Id,
				dto.MealPlanItemDay:            4,
				dto.MealPlanItemCategory:       dto.Breakfast,
				dto.MealPlanItemAmount:         5,
				dto.MealPlanItemServingsName:   otherMemberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: otherMemberIngredient.Servings[0].Amount,
			},
		},
	})
	otherMemberMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	testCases := []struct {
		testName, token string
		mealPlan        dto.MealPlan
		statusCode      int
	}{
		{
			testName:   "Successfully get meal plan",
			token:      memberloginResponse.Token,
			mealPlan:   memberMealPlan,
			statusCode: http.StatusOK,
		},
		{
			testName:   "Failed to get other user's meal plan",
			token:      memberloginResponse.Token,
			mealPlan:   otherMemberMealPlan,
			statusCode: http.StatusForbidden,
		},
		{
			testName:   "Failed to get a nonexistent meal plan",
			token:      memberloginResponse.Token,
			mealPlan:   dto.MealPlan{Id: uuid.New()},
			statusCode: http.StatusNotFound,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			res := client.GetMealPlan(testCase.token, testCase.mealPlan.Id)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("Expected the get meal plan to return %v, received %v", testCase.statusCode, res.StatusCode)
			}

			if testCase.statusCode == http.StatusOK {
				sut := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusOK)
				assert.Equal(t, sut, testCase.mealPlan)

			} else {
				res.Body.Close()
			}
		})
	}

}

func TestGetMealPlans(t *testing.T) {
	helpers.LoadDotEnv()

	member := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherMember := UserInfo{
		name:     "cassidy",
		email:    "casstadon@example.com",
		password: "passw0rd",
	}

	thirdMember := UserInfo{
		name:     "joey",
		email:    "secondlyphe@example.com",
		password: "passw0rd",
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
	memberloginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateUser(otherMember.name, otherMember.email, otherMember.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherMember.email, otherMember.password)
	otherMemberLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateUser(thirdMember.name, thirdMember.email, thirdMember.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(thirdMember.email, thirdMember.password)
	thirdMemberLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	//Create an ingredient for each user
	res = client.CreateIngredient(memberloginResponse.Token, map[dto.IngredientKeys]any{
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
	memberIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	res = client.CreateIngredient(otherMemberLoginResponse.Token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Enriched Long Grain White Rice",
		dto.IngredientCarbs:    decimal.NewFromInt(36),
		dto.IngredientProtein:  decimal.NewFromInt(3),
		dto.IngredientCalories: decimal.NewFromInt(160),
		dto.IngredientBrand:    "Food Lion",
		dto.IngredientAmount:   45,
		dto.IngredientUnitType: dto.Weight,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "grams",
				Amount: decimal.NewFromInt(1),
			},
		},
	})
	otherMemberIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	//Create random meal plans for each user
	res = client.CreateMealPlan(memberloginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Member's first meal plan",
		dto.MealPlanDescription: "This is a random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{
				dto.MealPlanItemIngredientId:   memberIngredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   memberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: memberIngredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   memberIngredient.Id,
				dto.MealPlanItemDay:            3,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   memberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: memberIngredient.Servings[0].Amount,
			},
		},
	})
	memberFirstMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	res = client.CreateMealPlan(memberloginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Member's second meal plan",
		dto.MealPlanDescription: "This is a random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{
				dto.MealPlanItemIngredientId:   memberIngredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   memberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: memberIngredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   memberIngredient.Id,
				dto.MealPlanItemDay:            3,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   memberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: memberIngredient.Servings[0].Amount,
			},
		},
	})
	memberSecondMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	memberMealPlans := []dto.MealPlan{memberFirstMealPlan, memberSecondMealPlan}

	res = client.CreateMealPlan(otherMemberLoginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Other member's first meal plan!!",
		dto.MealPlanDescription: "This is another random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{

				dto.MealPlanItemIngredientId:   otherMemberIngredient.Id,
				dto.MealPlanItemDay:            2,
				dto.MealPlanItemCategory:       dto.Lunch,
				dto.MealPlanItemAmount:         15,
				dto.MealPlanItemServingsName:   otherMemberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: otherMemberIngredient.Servings[0].Amount,
			},
			{

				dto.MealPlanItemIngredientId:   otherMemberIngredient.Id,
				dto.MealPlanItemDay:            4,
				dto.MealPlanItemCategory:       dto.Breakfast,
				dto.MealPlanItemAmount:         5,
				dto.MealPlanItemServingsName:   otherMemberIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: otherMemberIngredient.Servings[0].Amount,
			},
		},
	})
	res.Body.Close()

	testCases := []struct {
		testName, token string
		expected        []dto.MealPlan
		statusCode      int
	}{
		{
			testName:   "Member gets only their meal plans",
			expected:   memberMealPlans,
			token:      memberloginResponse.Token,
			statusCode: http.StatusOK,
		},
		{
			testName:   "Member with no meal plans receiveds an empty array",
			expected:   []dto.MealPlan{},
			token:      thirdMemberLoginResponse.Token,
			statusCode: http.StatusOK,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			res := client.GetMealPlans(testCase.token)
			sut := helpers.GetResponseObject[[]dto.MealPlan](t, res, http.StatusOK)
			assert.Equal(t, testCase.expected, sut)
		})
	}
}

func TestUpdateMealPlan(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherUser := UserInfo{
		name:     "cassidy",
		email:    "casstadon@example.com",
		password: "passw0rd",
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
	userLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateUser(otherUser.name, otherUser.email, otherUser.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherUser.email, otherUser.password)
	otherUserLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateIngredient(userLoginResponse.Token, map[dto.IngredientKeys]any{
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
	userIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	//Create user meal plan
	res = client.CreateMealPlan(userLoginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Member's first meal plan",
		dto.MealPlanDescription: "This is a random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{
				dto.MealPlanItemIngredientId:   userIngredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   userIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: userIngredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   userIngredient.Id,
				dto.MealPlanItemDay:            3,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   userIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: userIngredient.Servings[0].Amount,
			},
		},
	})
	userMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	testCases := []struct {
		testName, token, ownerToken string
		mealPlanId                  uuid.UUID
		payload                     map[string]any
		statusCode                  int
	}{
		{
			testName:   "Successfully update the name and description of a meal plan",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanName):        "New name!! 2000 calories Meal Plan",
				string(dto.MealPlanDescription): "This demonstrates that I'm able to update the meal plan metadata",
			},
			statusCode: http.StatusOK,
		},
		{
			testName:   "Successfully update meal plan items",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:             userMealPlan.Items[0].Id,
						Day:            userMealPlan.Items[0].Day + 1,
						Category:       dto.Snacks,
						Amount:         userMealPlan.Items[0].Amount.Add(decimal.NewFromInt(21)),
						ServingsName:   "Random Servings Type",
						ServingsAmount: decimal.NewFromInt(1331),
					},
				},
			},
			statusCode: http.StatusOK,
		},
		{
			testName:   "Attempting to update certain fields on the items, results in no changes",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:             userMealPlan.Items[0].Id,
						Name:           "New Name",
						Day:            userMealPlan.Items[0].Day + 1,
						Category:       dto.Snacks,
						ServingsName:   "Random Servings Type",
						ServingsAmount: decimal.NewFromInt(1331),
						Fats:           userMealPlan.Items[0].Fats.Add(decimal.NewFromInt(5)),
						Carbohydrates:  userMealPlan.Items[0].Carbohydrates.Add(decimal.NewFromInt(4)),
						Protein:        userMealPlan.Items[0].Protein.Add(decimal.NewFromInt(100)),
						Calories:       userMealPlan.Items[0].Calories.Add(decimal.NewFromInt(300)),
						UnitType:       !userMealPlan.Items[0].UnitType,
						Amount:         userMealPlan.Items[0].Amount,
						Brand:          "New brand",
						IngredientId:   uuid.New(),
						MealPlanId:     uuid.New(),
					},
				},
			},
			statusCode: http.StatusOK,
		},
		{
			testName:   "Successfully add meal plan items",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Name:           userIngredient.Name,
						Day:            7,
						Category:       dto.Breakfast,
						Fats:           userIngredient.Fats,
						Carbohydrates:  userIngredient.Carbohydrates,
						Protein:        userIngredient.Protein,
						Calories:       userIngredient.Calories,
						UnitType:       userIngredient.UnitType,
						Brand:          userIngredient.Brand,
						IngredientId:   userIngredient.Id,
						Amount:         decimal.NewFromInt(1923),
						ServingsName:   userIngredient.Servings[0].Name,
						ServingsAmount: userIngredient.Servings[0].Amount,
					},
				},
			},
			statusCode: http.StatusOK,
		},
		{
			testName:   "Successfully delete meal plan items",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanRemovedItems): []uuid.UUID{userMealPlan.Items[0].Id},
			},
			statusCode: http.StatusOK,
		},
		{
			testName:   "Fail to update another user's meal plan",
			token:      otherUserLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanName): "High-jacking your meal plan!",
			},
			statusCode: http.StatusForbidden,
		},
		{
			testName:   "Fail to update a nonexistent meal plan",
			token:      otherUserLoginResponse.Token,
			mealPlanId: uuid.New(),
			payload: map[string]any{
				string(dto.MealPlanName): "Do you exist?",
			},
			statusCode: http.StatusNotFound,
		},
		{
			testName:   "Updating meal plan with empty name results in no changes",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanName): "",
			},
			statusCode: http.StatusOK,
		},
		{
			testName:   "Fail to update a meal plan with a bad item day",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:  userMealPlan.Items[1].Id,
						Day: -1,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName:   "Fail to update a meal plan with a bad item category",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:       userMealPlan.Items[1].Id,
						Category: 1331,
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName:   "Fail to update a meal plan with a bad item amount",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:     userMealPlan.Items[1].Id,
						Amount: decimal.NewFromInt(0),
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName:   "Fail to update a meal plan with a bad item servings name",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:           userMealPlan.Items[1].Id,
						ServingsName: "",
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName:   "Fail to update a meal plan with a bad item servings amount",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Id:             userMealPlan.Items[1].Id,
						ServingsAmount: decimal.NewFromInt(-1),
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName:   "Fail to create a new meal plan item with a nonexistent ingredient id",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanItems): []dto.MealPlanItem{
					{
						Name:           userIngredient.Name,
						Day:            7,
						Category:       dto.Breakfast,
						IngredientId:   uuid.New(),
						ServingsName:   "Something",
						ServingsAmount: decimal.NewFromInt(50),
					},
				},
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName:   "Removing a nonexistent meal plan item results in no changes",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			payload: map[string]any{
				string(dto.MealPlanRemovedItems): []uuid.UUID{uuid.New()},
			},
			statusCode: http.StatusOK,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			//Get current meal plan
			var currMealPlan dto.MealPlan
			if testCase.statusCode != http.StatusNotFound {
				res := client.GetMealPlan(testCase.ownerToken, testCase.mealPlanId)
				currMealPlan = helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusOK)
			}

			//Update the meal plan
			res := client.UpdateMealPlan(testCase.token, testCase.mealPlanId, testCase.payload)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("Expected update meal plan to return %v, received %v", testCase.statusCode, res.StatusCode)
			}

			if testCase.statusCode == http.StatusNotFound {
				res.Body.Close()
				return
			}

			var (
				expectedMealPlan, sut dto.MealPlan
			)

			if testCase.statusCode == http.StatusOK {
				expectedMealPlan = currMealPlan.UpdateClone(testCase.payload).Normalize()
				sut = helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusOK).Normalize()
			} else {
				expectedMealPlan = currMealPlan.Normalize()
				res.Body.Close()
				res = client.GetMealPlan(testCase.ownerToken, testCase.mealPlanId)
				sut = helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusOK).Normalize()

			}

			assert.Equal(t, expectedMealPlan, sut)

		})
	}
}

func TestDeleteMealPlan(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherUser := UserInfo{
		name:     "cassidy",
		email:    "casstadon@example.com",
		password: "passw0rd",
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
	userLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateUser(otherUser.name, otherUser.email, otherUser.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherUser.email, otherUser.password)
	otherUserLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

	res = client.CreateIngredient(userLoginResponse.Token, map[dto.IngredientKeys]any{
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
	userIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	//Create user meal plans
	res = client.CreateMealPlan(userLoginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName:        "Member's first meal plan",
		dto.MealPlanDescription: "This is a random description",
		dto.MealPlanItems: []map[dto.MealPlanItemKeys]any{
			{
				dto.MealPlanItemIngredientId:   userIngredient.Id,
				dto.MealPlanItemDay:            1,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         2,
				dto.MealPlanItemServingsName:   userIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: userIngredient.Servings[0].Amount,
			},
			{
				dto.MealPlanItemIngredientId:   userIngredient.Id,
				dto.MealPlanItemDay:            3,
				dto.MealPlanItemCategory:       dto.Dinner,
				dto.MealPlanItemAmount:         1,
				dto.MealPlanItemServingsName:   userIngredient.Servings[0].Name,
				dto.MealPlanItemServingsAmount: userIngredient.Servings[0].Amount,
			},
		},
	})
	userMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	res = client.CreateMealPlan(userLoginResponse.Token, map[dto.MealPlanKeys]any{
		dto.MealPlanName: "Might delete later",
	})
	secondUserMealPlan := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusCreated)

	testCases := []struct {
		testName, token, ownerToken string
		mealPlanId                  uuid.UUID
		statusCode                  int
	}{
		{
			testName:   "Successfully delete a meal plan",
			token:      userLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: secondUserMealPlan.Id,
			statusCode: http.StatusNoContent,
		},
		{
			testName:   "Fail to delete another user's meal plan",
			token:      otherUserLoginResponse.Token,
			ownerToken: userLoginResponse.Token,
			mealPlanId: userMealPlan.Id,
			statusCode: http.StatusForbidden,
		},
		{
			testName:   "Fail to delete a nonexistent meal plan",
			token:      userLoginResponse.Token,
			mealPlanId: uuid.New(),
			statusCode: http.StatusNotFound,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			//Get current meal plan
			var currMealPlan dto.MealPlan
			if testCase.statusCode != http.StatusNotFound {
				res := client.GetMealPlan(testCase.ownerToken, testCase.mealPlanId)
				currMealPlan = helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusOK)
			}

			//Delete the meal plan
			res := client.DeleteMealPlan(testCase.token, testCase.mealPlanId)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("Expected delete meal plan to return %v, received %v", testCase.statusCode, res.StatusCode)
			}
			res.Body.Close()

			if testCase.statusCode == http.StatusNotFound {
				return
			}

			res = client.GetMealPlan(testCase.ownerToken, testCase.mealPlanId)

			if testCase.statusCode == http.StatusNoContent {
				res.Body.Close()
				if res.StatusCode != http.StatusNotFound {
					t.Fatalf("Expected getting the deleted meal plan to return 404, received %d", res.StatusCode)
				}
			} else {
				res = client.GetMealPlan(testCase.ownerToken, testCase.mealPlanId)
				sut := helpers.GetResponseObject[dto.MealPlan](t, res, http.StatusOK).Normalize()
				assert.Equal(t, currMealPlan.Normalize(), sut)
			}
		})
	}
}
