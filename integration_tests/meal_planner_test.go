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

func CreateIngredientKindMealPlannerItem(itemId, userId uuid.UUID, ingredients map[uuid.UUID]dto.IngredientResponse, params map[dto.MealPlannerItemKeys]any) dto.UserMealPlannerItem {
	item := dto.UserMealPlannerItem{Id: itemId}
	if amountVal, ok := params[dto.MealPlannerItemAmount]; ok {
		amount := amountVal.(decimal.Decimal)
		if ingId, ok := params[dto.MealPlannerItemIngredientId]; ok {
			if ing, ok := ingredients[ingId.(uuid.UUID)]; ok {
				item.Name = ing.Name
				item.Fats = ing.Fats.Mul(amount).Normalize()
				item.Carbohydrates = ing.Carbohydrates.Mul(amount).Normalize()
				item.Protein = ing.Protein.Mul(amount).Normalize()
				item.Calories = ing.Calories.Mul(amount).Normalize()
				item.UnitType = ing.UnitType
				item.Brand = ing.Brand
				item.IngredientId = ing.Id
			}
		}
		item.Amount = amount
	}

	if date, ok := params[dto.MealPlannerItemDate]; ok {
		item.Date = date.(time.Time)
	}

	if category, ok := params[dto.MealPlannerItemCategory]; ok {
		item.Category = category.(dto.Category)
	}

	if servingsName, ok := params[dto.MealPlannerItemServingsName]; ok {
		item.ServingsName = servingsName.(string)
	}

	if servingsAmount, ok := params[dto.MealPlannerItemAmountInServings]; ok {
		item.ServingsAmount = servingsAmount.(decimal.Decimal)
	}

	item.Kind = "user"
	item.UserId = userId

	return item
}

func CreateMealKindMealPlannerItems(mealPlan dto.MealPlan, instanceId uuid.UUID, ingredients map[uuid.UUID]dto.IngredientResponse, params map[dto.MealPlannerItemKeys]any) []dto.UserMealPlannerItem {
	items := make([]dto.UserMealPlannerItem, 0, len(mealPlan.Items))
	if startDateVal, ok := params[dto.MealPlannerItemMealPlanStartDate]; ok {
		startDate := startDateVal.(time.Time)
		for _, item := range mealPlan.Items {
			items = append(items, dto.UserMealPlannerItem{
				Id:                 uuid.Nil,
				Name:               item.Name,
				Date:               startDate.Add(time.Duration(item.Day*24) * time.Hour),
				Category:           item.Category,
				Fats:               item.Fats.Normalize(),
				Carbohydrates:      item.Carbohydrates.Normalize(),
				Protein:            item.Protein.Normalize(),
				Calories:           item.Calories.Normalize(),
				UnitType:           item.UnitType,
				Brand:              item.Brand,
				IngredientId:       item.IngredientId,
				Amount:             item.Amount.Normalize(),
				ServingsName:       item.ServingsName,
				ServingsAmount:     item.ServingsAmount.Normalize(),
				UserId:             mealPlan.UserId,
				Kind:               "user",
				MealPlanInstanceId: instanceId,
			})
		}
	}
	return items
}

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
				dto.MealPlannerItemIngredientId:     ingredient.Id,
				dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
				dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
				dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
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
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:     ingredient.Id,
				dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(0),
				dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
				dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "returns bad request when creating an ingredient meal planner item with negative amount",
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:     ingredient.Id,
				dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(-1),
				dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
				dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "returns bad request when creating an ingredient meal planner item with negative amount in servings",
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:     ingredient.Id,
				dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(1),
				dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
				dto.MealPlannerItemAmountInServings: decimal.NewFromInt(-1),
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "returns bad request when servings name is empty for ingredient meal planner item",
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:     ingredient.Id,
				dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(0),
				dto.MealPlannerItemServingsName:     "",
				dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusBadRequest,
		},
		{
			testName: "returns not found when trying to get non existent ingredient",
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:     uuid.New(),
				dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
				dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
				dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusNotFound,
		},
		{
			testName: "returns internal service error when passing an invalid time for ingredient meal planner item",
			kind:     dto.IngredientKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemIngredientId:     ingredient.Id,
				dto.MealPlannerItemDate:             "bad VAlue",
				dto.MealPlannerItemCategory:         dto.Lunch,
				dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
				dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
				dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
			},
			statusCode: http.StatusInternalServerError,
		},
		{
			testName: "returns not found whne trying to get a non existent meal plan",
			kind:     dto.MealPlanKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemMealPlanId:        uuid.New(),
				dto.MealPlannerItemMealPlanStartDate: time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
			},
			statusCode: http.StatusNotFound,
		},
		{
			testName: "returns internal service error when passing an invalid time for meal plan meal planner item",
			kind:     dto.MealPlanKind,
			params: map[dto.MealPlannerItemKeys]any{
				dto.MealPlannerItemMealPlanId:        mealPlan.Id,
				dto.MealPlannerItemMealPlanStartDate: "bad VAlue",
			},
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			res := client.CreateMealPlannerItem(token, testCase.kind, testCase.params)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("Expected create meal planner item to return %d, received %d", testCase.statusCode, res.StatusCode)
			}

			if testCase.statusCode == http.StatusCreated {
				switch testCase.kind {
				case dto.IngredientKind:
					sut := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated).Normalize()
					expected := CreateIngredientKindMealPlannerItem(sut.Id, loginResponse.Id, map[uuid.UUID]dto.IngredientResponse{ingredient.Id: ingredient}, testCase.params).Normalize()
					assert.Equal(t, expected, sut)
				case dto.MealPlanKind:
					sut := helpers.GetResponseObject[[]dto.UserMealPlannerItem](t, res, http.StatusCreated)
					for i, item := range sut {
						item.Id = uuid.Nil
						item = item.Normalize()
						sut[i] = item
					}
					expected := CreateMealKindMealPlannerItems(mealPlan, sut[0].MealPlanInstanceId, map[uuid.UUID]dto.IngredientResponse{ingredient.Id: ingredient}, testCase.params)
					assert.Equal(t, expected, sut)
				}
			}

		})
	}
}

func TestGetMealPlannerItem(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherUser := UserInfo{
		name:     "cassidy",
		email:    "Casstadon@example.com",
		password: "very-secreto",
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

	res = client.CreateUser(otherUser.name, otherUser.email, otherUser.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherUser.email, otherUser.password)
	otherUserLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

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

	res = client.CreateIngredient(otherUserLoginResponse.Token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Organic Whole Milk",
		dto.IngredientProtein:  8,
		dto.IngredientFats:     0.5,
		dto.IngredientCarbs:    13,
		dto.IngredientCalories: 160,
		dto.IngredientBrand:    "Horizon Organic",
		dto.IngredientAmount:   240,
		dto.IngredientUnitType: dto.Volume,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "Cups",
				Amount: decimal.NewFromInt(240),
			},
			{
				Name:   "1/4 Cups",
				Amount: decimal.NewFromInt(60),
			},
			{
				Name:   "1/2 Cups",
				Amount: decimal.NewFromInt(120),
			},
			{
				Name:   "2 Cups",
				Amount: decimal.NewFromInt(240),
			},
		},
	})

	otherUserIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)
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

	res = client.CreateMealPlannerItem(token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:     ingredient.Id,
		dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:         dto.Lunch,
		dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
		dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
		dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
	})

	userIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)

	res = client.CreateMealPlannerItem(otherUserLoginResponse.Token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:   otherUserIngredient.Id,
		dto.MealPlannerItemDate:           time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:       dto.Dinner,
		dto.MealPlannerItemAmount:         decimal.NewFromInt(5),
		dto.MealPlannerItemServingsName:   otherUserIngredient.Servings[0].Name,
		dto.MealPlannerItemServingsAmount: otherUserIngredient.Servings[0].Amount,
	})

	otherUserIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)

	res = client.CreateMealPlannerItem(token, dto.MealPlanKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemMealPlanId:        mealPlan.Id,
		dto.MealPlannerItemMealPlanStartDate: time.Date(2026, time.November, 27, 0, 0, 0, 0, time.UTC),
	})
	userMealPlanMealPlannerItems := helpers.GetResponseObject[[]dto.UserMealPlannerItem](t, res, http.StatusCreated)

	testCases := []struct {
		testName, token string
		itemId          uuid.UUID
		expected        dto.UserMealPlannerItem
		statusCode      int
	}{
		{
			testName:   "Successfully retrieves an ingredient kind meal planner item",
			itemId:     userIngredientMealPlannerItem.Id,
			expected:   userIngredientMealPlannerItem.Normalize(),
			statusCode: http.StatusOK,
			token:      token,
		},
		{
			testName:   "Successfully retrieves an meal plan kind of meal planner item",
			itemId:     userMealPlanMealPlannerItems[0].Id,
			expected:   userMealPlanMealPlannerItems[0].Normalize(),
			statusCode: http.StatusOK,
			token:      token,
		},
		{
			testName:   "Fails to retrieve a meal planner item for another user",
			itemId:     otherUserIngredientMealPlannerItem.Id,
			statusCode: http.StatusForbidden,
			token:      token,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			res := client.GetMealPlannerItem(testCase.token, testCase.itemId)
			if res.StatusCode != testCase.statusCode {
				res.Body.Close()
				t.Fatalf("Expected get meal planner item to return %d, received %d", testCase.statusCode, res.StatusCode)
			}

			if testCase.statusCode == http.StatusOK {
				sut := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusOK)
				sut = sut.Normalize()
				assert.Equal(t, testCase.expected, sut)

			} else {
				res.Body.Close()
			}

		})
	}

}

func TestGetMealPlannerItems(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherUser := UserInfo{
		name:     "cassidy",
		email:    "Casstadon@example.com",
		password: "very-secreto",
	}

	userMealPlannerItems := dto.UserMealPlannerItems{}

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

	res = client.CreateUser(otherUser.name, otherUser.email, otherUser.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherUser.email, otherUser.password)
	otherUserLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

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

	res = client.CreateIngredient(otherUserLoginResponse.Token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Organic Whole Milk",
		dto.IngredientProtein:  8,
		dto.IngredientFats:     0.5,
		dto.IngredientCarbs:    13,
		dto.IngredientCalories: 160,
		dto.IngredientBrand:    "Horizon Organic",
		dto.IngredientAmount:   240,
		dto.IngredientUnitType: dto.Volume,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "Cups",
				Amount: decimal.NewFromInt(240),
			},
			{
				Name:   "1/4 Cups",
				Amount: decimal.NewFromInt(60),
			},
			{
				Name:   "1/2 Cups",
				Amount: decimal.NewFromInt(120),
			},
			{
				Name:   "2 Cups",
				Amount: decimal.NewFromInt(240),
			},
		},
	})

	otherUserIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)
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

	res = client.CreateMealPlannerItem(token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:     ingredient.Id,
		dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:         dto.Lunch,
		dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
		dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
		dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
	})

	userIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)
	userMealPlannerItems = append(userMealPlannerItems, userIngredientMealPlannerItem)

	res = client.CreateMealPlannerItem(otherUserLoginResponse.Token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:   otherUserIngredient.Id,
		dto.MealPlannerItemDate:           time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:       dto.Dinner,
		dto.MealPlannerItemAmount:         decimal.NewFromInt(5),
		dto.MealPlannerItemServingsName:   otherUserIngredient.Servings[0].Name,
		dto.MealPlannerItemServingsAmount: otherUserIngredient.Servings[0].Amount,
	})

	res.Body.Close()

	res = client.CreateMealPlannerItem(token, dto.MealPlanKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemMealPlanId:        mealPlan.Id,
		dto.MealPlannerItemMealPlanStartDate: time.Date(2026, time.November, 20, 0, 0, 0, 0, time.UTC),
	})
	userMealPlanMealPlannerItems := helpers.GetResponseObject[[]dto.UserMealPlannerItem](t, res, http.StatusCreated)
	userMealPlannerItems = append(userMealPlannerItems, userMealPlanMealPlannerItems...)

	testCases := []struct {
		testName           string
		startDate, endDate time.Time
		statusCode         int
	}{
		{
			testName:   "Get meal plan for one day",
			startDate:  time.Date(2026, time.November, 19, 1, 1, 1, 1, time.UTC),
			endDate:    time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
			statusCode: http.StatusOK,
		},
		{
			testName:   "Get meal plan for one day while omitting the end date",
			startDate:  time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
			statusCode: http.StatusOK,
		},
		{
			testName:   "Get meal plan for multiple days",
			startDate:  time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
			endDate:    time.Date(2026, time.November, 27, 0, 0, 0, 0, time.UTC),
			statusCode: http.StatusOK,
		},
		{
			testName:   "Receive bad request when end date is before the start date",
			startDate:  time.Date(2026, time.November, 27, 0, 0, 0, 0, time.UTC),
			endDate:    time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
			statusCode: http.StatusBadRequest,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			startDate := &testCase.startDate
			var endDate *time.Time
			zeroTime := time.Time{}
			if testCase.endDate != zeroTime {
				endDate = &testCase.endDate
			} else {
				endDate = startDate
			}
			res := client.GetMealPlannerItems(token, startDate, endDate)
			if res.StatusCode != testCase.statusCode {
				res.Body.Close()
				t.Fatalf("expected get meal planner items to return %d, received %d", testCase.statusCode, res.StatusCode)
			}
			if res.StatusCode == http.StatusOK {
				sut := helpers.GetResponseObject[[]dto.UserMealPlannerItem](t, res, http.StatusOK)
				for index, mealPlannerItem := range sut {
					sut[index] = mealPlannerItem.Normalize()
				}
				expected := userMealPlannerItems.GetItemsByRange(*startDate, *endDate)
				assert.ElementsMatch(t, expected, sut)
			} else {
				res.Body.Close()
			}
		})
	}
}

func TestUpdateUserMealPlannerItem(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherUser := UserInfo{
		name:     "cassidy",
		email:    "Casstadon@example.com",
		password: "very-secreto",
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

	res = client.CreateUser(otherUser.name, otherUser.email, otherUser.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherUser.email, otherUser.password)
	otherUserLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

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

	res = client.CreateIngredient(otherUserLoginResponse.Token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Organic Whole Milk",
		dto.IngredientProtein:  8,
		dto.IngredientFats:     0.5,
		dto.IngredientCarbs:    13,
		dto.IngredientCalories: 160,
		dto.IngredientBrand:    "Horizon Organic",
		dto.IngredientAmount:   240,
		dto.IngredientUnitType: dto.Volume,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "Cups",
				Amount: decimal.NewFromInt(240),
			},
			{
				Name:   "1/4 Cups",
				Amount: decimal.NewFromInt(60),
			},
			{
				Name:   "1/2 Cups",
				Amount: decimal.NewFromInt(120),
			},
			{
				Name:   "2 Cups",
				Amount: decimal.NewFromInt(240),
			},
		},
	})

	otherUserIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)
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

	res = client.CreateMealPlannerItem(token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:     ingredient.Id,
		dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:         dto.Lunch,
		dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
		dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
		dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
	})

	userIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)

	res = client.CreateMealPlannerItem(otherUserLoginResponse.Token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:   otherUserIngredient.Id,
		dto.MealPlannerItemDate:           time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:       dto.Dinner,
		dto.MealPlannerItemAmount:         decimal.NewFromInt(5),
		dto.MealPlannerItemServingsName:   otherUserIngredient.Servings[0].Name,
		dto.MealPlannerItemServingsAmount: otherUserIngredient.Servings[0].Amount,
	})

	otherUserIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)

	res = client.CreateMealPlannerItem(token, dto.MealPlanKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemMealPlanId:        mealPlan.Id,
		dto.MealPlannerItemMealPlanStartDate: time.Date(2026, time.November, 20, 0, 0, 0, 0, time.UTC),
	})
	userMealPlanMealPlannerItems := helpers.GetResponseObject[[]dto.UserMealPlannerItem](t, res, http.StatusCreated)
	//Test cases:
	// good: update all values, update while missing optional parameters,
	// bad: modify another user's meal planner item, bad date, bad category, negative amount, empty servings name, negative servings amount
	testCases := []struct {
		testName, mealPlannerItemUserToken string
		id                                 uuid.UUID
		params                             map[string]any
		statusCode                         int
	}{
		{
			testName: "Successfully update all fields",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemDate):             time.Now(),
				string(dto.MealPlannerItemCategory):         dto.Breakfast,
				string(dto.MealPlannerItemAmount):           decimal.NewFromInt(4),
				string(dto.MealPlannerItemServingsName):     "New Servings name, who dis?",
				string(dto.MealPlannerItemAmountInServings): 1331,
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusOK,
		},
		{
			testName: "Successfully update the date only",
			id:       userMealPlanMealPlannerItems[0].Id,
			params: map[string]any{
				string(dto.MealPlannerItemDate): time.Now(),
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusOK,
		},
		{
			testName: "Successfully update the category only",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemCategory): dto.Snacks,
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusOK,
		},
		{
			testName: "Successfully update the amount only",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemAmount): decimal.NewFromInt(10),
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusOK,
		},
		{
			testName: "Successfully update the servings name only",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemServingsName): "Even newer servings name",
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusOK,
		},
		{
			testName: "Successfully update the servings amount only",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemServingsAmount): 256,
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusOK,
		},
		{
			testName: "Fails to update with a bad date",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemDate): "bad date",
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusInternalServerError,
		},
		{
			testName: "Fails to update with a bad category",
			id:       userIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemCategory): 21,
			},
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusBadRequest,
		},
		/*		{
							testName: "Fails to update with a negative amount",
							id:       userIngredientMealPlannerItem.Id,
							params: map[string]any{
								string(dto.MealPlannerItemAmount): -21,
							},
							mealPlannerItemUserToken: token,
							statusCode:               http.StatusBadRequest,
						},
						{
							testName: "Fails to update with a zero amount",
							id:       userIngredientMealPlannerItem.Id,
							params: map[string]any{
								string(dto.MealPlannerItemAmount): 0,
							},
							mealPlannerItemUserToken: token,
							statusCode:               http.StatusBadRequest,
						},
				{
					testName: "Fails to update with an empty servings name",
					id:       userIngredientMealPlannerItem.Id,
					params: map[string]any{
						string(dto.MealPlannerItemServingsName): "",
					},
					mealPlannerItemUserToken: token,
					statusCode:               http.StatusBadRequest,
				},

					{
						testName: "Fails to update with a negative serings amount",
						id:       userIngredientMealPlannerItem.Id,
						params: map[string]any{
							string(dto.MealPlannerItemAmountInServings): -1,
						},
						mealPlannerItemUserToken: token,
						statusCode:               http.StatusBadRequest,
					},*/
		{
			testName: "Fails to update another user's meal planner item",
			id:       otherUserIngredientMealPlannerItem.Id,
			params: map[string]any{
				string(dto.MealPlannerItemCategory): dto.Snacks,
			},
			mealPlannerItemUserToken: otherUserLoginResponse.Token,
			statusCode:               http.StatusForbidden,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			var prevMealPlannerItem dto.UserMealPlannerItem

			res := client.GetMealPlannerItem(testCase.mealPlannerItemUserToken, testCase.id)
			if res.StatusCode == http.StatusOK {
				prevMealPlannerItem = helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusOK)
			} else {
				res.Body.Close()
			}

			res = client.UpdateMealPlannerItem(token, testCase.id, testCase.params)
			if res.StatusCode != testCase.statusCode {
				t.Fatalf("expected update meal planner item to return %d, received %d", testCase.statusCode, res.StatusCode)

			}

			if res.StatusCode == http.StatusOK {
				currFoodItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusOK).Normalize()
				expectedFoodItem := prevMealPlannerItem.UpdateClone(testCase.params).Normalize()
				assert.Equal(t, expectedFoodItem, currFoodItem)

				t.Log(currFoodItem.Normalize().Amount)
			} else {
				res.Body.Close()

				if res.StatusCode != http.StatusNotFound {
					res := client.GetMealPlannerItem(testCase.mealPlannerItemUserToken, testCase.id)
					currMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusOK)
					assert.Equal(t, prevMealPlannerItem.Normalize(), currMealPlannerItem.Normalize())
				}
			}

		})
	}
}

func TestDeleteUserMealPlannerItem(t *testing.T) {
	helpers.LoadDotEnv()

	user := UserInfo{
		name:     "jonathan",
		email:    "Jon@example.com",
		password: "very-secret",
	}

	otherUser := UserInfo{
		name:     "cassidy",
		email:    "Casstadon@example.com",
		password: "very-secreto",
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

	res = client.CreateUser(otherUser.name, otherUser.email, otherUser.password)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status created, got: %d", res.StatusCode)
	}
	res.Body.Close()

	res = client.LoginUser(otherUser.email, otherUser.password)
	otherUserLoginResponse := helpers.GetResponseObject[dto.UserLoginResponse](t, res, http.StatusOK)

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

	res = client.CreateIngredient(otherUserLoginResponse.Token, map[dto.IngredientKeys]any{
		dto.IngredientName:     "Organic Whole Milk",
		dto.IngredientProtein:  8,
		dto.IngredientFats:     0.5,
		dto.IngredientCarbs:    13,
		dto.IngredientCalories: 160,
		dto.IngredientBrand:    "Horizon Organic",
		dto.IngredientAmount:   240,
		dto.IngredientUnitType: dto.Volume,
		dto.IngredientServings: []dto.ServingInfo{
			{
				Name:   "Cups",
				Amount: decimal.NewFromInt(240),
			},
			{
				Name:   "1/4 Cups",
				Amount: decimal.NewFromInt(60),
			},
			{
				Name:   "1/2 Cups",
				Amount: decimal.NewFromInt(120),
			},
			{
				Name:   "2 Cups",
				Amount: decimal.NewFromInt(240),
			},
		},
	})

	otherUserIngredient := helpers.GetResponseObject[dto.IngredientResponse](t, res, http.StatusCreated)

	res = client.CreateMealPlannerItem(token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:     ingredient.Id,
		dto.MealPlannerItemDate:             time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:         dto.Lunch,
		dto.MealPlannerItemAmount:           decimal.NewFromInt(2),
		dto.MealPlannerItemServingsName:     ingredient.Servings[0].Name,
		dto.MealPlannerItemAmountInServings: ingredient.Servings[0].Amount,
	})

	userIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)

	res = client.CreateMealPlannerItem(otherUserLoginResponse.Token, dto.IngredientKind, map[dto.MealPlannerItemKeys]any{
		dto.MealPlannerItemIngredientId:   otherUserIngredient.Id,
		dto.MealPlannerItemDate:           time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC),
		dto.MealPlannerItemCategory:       dto.Dinner,
		dto.MealPlannerItemAmount:         decimal.NewFromInt(5),
		dto.MealPlannerItemServingsName:   otherUserIngredient.Servings[0].Name,
		dto.MealPlannerItemServingsAmount: otherUserIngredient.Servings[0].Amount,
	})

	otherUserIngredientMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusCreated)

	testCases := []struct {
		testName, mealPlannerItemUserToken string
		id                                 uuid.UUID
		statusCode                         int
	}{
		{
			testName:                 "Successfully delete an user's meal planner item",
			id:                       userIngredientMealPlannerItem.Id,
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusNoContent,
		},
		{
			testName:                 "Receive not found when deleting a nonexistent meal planner item",
			id:                       uuid.New(),
			mealPlannerItemUserToken: token,
			statusCode:               http.StatusNotFound,
		},
		{
			testName:                 "Receive forbidden when deleting another user's meal planner item",
			id:                       otherUserIngredientMealPlannerItem.Id,
			mealPlannerItemUserToken: otherUserLoginResponse.Token,
			statusCode:               http.StatusForbidden,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.testName, func(t *testing.T) {
			var prevMealPlannerItem dto.UserMealPlannerItem

			res := client.GetMealPlannerItem(testCase.mealPlannerItemUserToken, testCase.id)

			if res.StatusCode == http.StatusOK {
				prevMealPlannerItem = helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusOK).Normalize()
			} else {
				res.Body.Close()
			}

			res = client.DeleteMealPlannerItem(token, testCase.id)
			res.Body.Close()

			if res.StatusCode != testCase.statusCode {
				t.Fatalf("expected delete meal planner item to return %d, received %d", testCase.statusCode, res.StatusCode)
			}

			res = client.GetMealPlannerItem(testCase.mealPlannerItemUserToken, testCase.id)

			switch testCase.statusCode {
			case http.StatusNoContent:
				res.Body.Close()
				if res.StatusCode != http.StatusNotFound {
					t.Fatalf("expected not to find the ingredient, received %d", res.StatusCode)
				}
			case http.StatusForbidden:
				currMealPlannerItem := helpers.GetResponseObject[dto.UserMealPlannerItem](t, res, http.StatusOK).Normalize()
				assert.Equal(t, prevMealPlannerItem, currMealPlannerItem)
			default:
				res.Body.Close()
			}
		})
	}
}
