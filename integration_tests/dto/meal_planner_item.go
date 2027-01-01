package dto

import (
	"github.com/google/uuid"
	"github.com/jmservic/feast/integration_tests/helpers"
	"github.com/shopspring/decimal"
	"slices"
	"time"
)

type MealPlannerItem interface {
}

type UserMealPlannerItem struct {
	Id                 uuid.UUID       `json:"id"`
	Name               string          `json:"name"`
	Date               time.Time       `json:"date"`
	Category           Category        `json:"category"`
	Fats               decimal.Decimal `json:"fats"`
	Carbohydrates      decimal.Decimal `json:"carbohydrates"`
	Protein            decimal.Decimal `json:"protein"`
	Calories           decimal.Decimal `json:"calories"`
	UnitType           Measurement     `json:"unit_type"`
	Brand              string          `json:"brand"`
	IngredientId       uuid.UUID       `json:"ingredient_id"`
	Amount             decimal.Decimal `json:"amount"`
	ServingsName       string          `json:"servings_name"`
	ServingsAmount     decimal.Decimal `json:"servings_amount"`
	UserId             uuid.UUID       `json:"user_id"`
	Kind               string          `json:"kind"`
	MealPlanInstanceId uuid.UUID       `json:"meal_plan_instance_id"`
	FoodLogId          uuid.UUID       `json:"food_log_id"`
}

func (mPI UserMealPlannerItem) Normalize() UserMealPlannerItem {
	mPI.Fats = mPI.Fats.Normalize()
	mPI.Carbohydrates = mPI.Carbohydrates.Normalize()
	mPI.Protein = mPI.Protein.Normalize()
	mPI.Calories = mPI.Calories.Normalize()
	mPI.Amount = mPI.Amount.Normalize()
	mPI.ServingsAmount = mPI.ServingsAmount.Normalize()
	return mPI
}

func (mPI UserMealPlannerItem) UpdateClone(updates map[string]any) UserMealPlannerItem {
	oldAmount := mPI.Amount
	if amountVal, ok := updates[string(MealPlannerItemAmount)]; ok {
		newAmount, _ := helpers.CreateDecimal(amountVal)
		if !newAmount.IsPositive() {
			return mPI
		}

		mPI.Fats = mPI.Fats.Div(oldAmount).Mul(newAmount)
		mPI.Carbohydrates = mPI.Carbohydrates.Div(oldAmount).Mul(newAmount)
		mPI.Protein = mPI.Protein.Div(oldAmount).Mul(newAmount)
		mPI.Calories = mPI.Calories.Div(oldAmount).Mul(newAmount)
		mPI.Amount = newAmount
	}

	for key, value := range updates {
		mealPlannerItemKey := MealPlannerItemKeys(key)
		switch mealPlannerItemKey {
		case MealPlannerItemDate:
			year, month, day := value.(time.Time).Date()
			mPI.Date = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		case MealPlannerItemCategory:
			mPI.Category = value.(Category)
		case MealPlannerItemServingsName:
			mPI.ServingsName = value.(string)
		case MealPlannerItemAmountInServings:
			decimalVal, _ := helpers.CreateDecimal(value)
			oldServingsAmount := mPI.Amount
			if oldServingsAmount.IsZero() {
				oldServingsAmount = decimal.NewFromInt(1)
			}
			newServingsAmount := decimalVal
			if newServingsAmount.IsZero() {
				newServingsAmount = decimal.NewFromInt(1)
			}
			mPI.Fats = mPI.Fats.Div(oldServingsAmount).Mul(newServingsAmount)
			mPI.Carbohydrates = mPI.Carbohydrates.Div(oldServingsAmount).Mul(newServingsAmount)
			mPI.Protein = mPI.Protein.Div(oldServingsAmount).Mul(newServingsAmount)
			mPI.Calories = mPI.Calories.Div(oldServingsAmount).Mul(newServingsAmount)

			mPI.ServingsAmount = decimalVal
		}
	}

	return mPI
}

type HouseholdMealPlannerItem struct {
	Id                 uuid.UUID               `json:"id"`
	Name               string                  `json:"name"`
	Date               time.Time               `json:"date"`
	Category           Category                `json:"category"`
	Fats               decimal.Decimal         `json:"fats"`
	Carbohydrates      decimal.Decimal         `json:"carbohydrates"`
	Protein            decimal.Decimal         `json:"protein"`
	Calories           decimal.Decimal         `json:"calories"`
	UnitType           Measurement             `json:"unit_type"`
	Brand              string                  `json:"brand"`
	IngredientId       uuid.UUID               `json:"ingredient_id"`
	Amount             decimal.Decimal         `json:"amount"`
	ServingsName       string                  `json:"servings_name"`
	ServingsAmount     decimal.Decimal         `json:"servings_amount"`
	UserId             uuid.UUID               `json:"user_id"`
	HouseholdId        uuid.UUID               `json:"household_id"`
	HouseholdMembers   []HouseholdMemberAmount `json:"members"`
	Kind               string                  `json:"kind"`
	MealPlanInstanceId uuid.UUID               `json:"meal_plan_instance_id"`
	FoodLogId          uuid.UUID               `json:"food_log_id"`
}

type HouseholdMemberAmount struct {
	Id     uuid.UUID       `json:"id"`
	Amount decimal.Decimal `json:"amount"`
}

type MealPlannerItemType string

const (
	IngredientKind MealPlannerItemType = "ingredient"
	MealPlanKind   MealPlannerItemType = "meal_plan"
)

type MealPlannerItemKeys string

const (
	MealPlannerItemId                 MealPlannerItemKeys = "id"
	MealPlannerItemName               MealPlannerItemKeys = "name"
	MealPlannerItemDate               MealPlannerItemKeys = "date"
	MealPlannerItemCategory           MealPlannerItemKeys = "category"
	MealPlannerItemFats               MealPlannerItemKeys = "fats"
	MealPlannerItemCarbohydrates      MealPlannerItemKeys = "carbohydrates"
	MealPlannerItemProtein            MealPlannerItemKeys = "protein"
	MealPlannerItemCalories           MealPlannerItemKeys = "calories"
	MealPlannerItemUnitType           MealPlannerItemKeys = "unit_type"
	MealPlannerItemBrand              MealPlannerItemKeys = "brand"
	MealPlannerItemIngredientId       MealPlannerItemKeys = "ingredient_id"
	MealPlannerItemAmount             MealPlannerItemKeys = "amount"
	MealPlannerItemServingsName       MealPlannerItemKeys = "servings_name"
	MealPlannerItemServingsAmount     MealPlannerItemKeys = "servings_amount"
	MealPlannerItemAmountInServings   MealPlannerItemKeys = "amount_in_servings"
	MealPlannerItemUserId             MealPlannerItemKeys = "user_id"
	MealPlannerItemKind               MealPlannerItemKeys = "kind"
	MealPlannerItemMealPlanInstanceId MealPlannerItemKeys = "meal_plan_instance_id"
	MealPlannerItemFoodLogId          MealPlannerItemKeys = "food_log_id"
	MealPlannerItemMealPlanId         MealPlannerItemKeys = "meal_plan_id"
	MealPlannerItemMealPlanStartDate  MealPlannerItemKeys = "start_date"
)

type HouseholdMealPlannerItemKeys string

const ()

type UserMealPlannerItems []UserMealPlannerItem

func (items UserMealPlannerItems) GetItemsByRange(startTime, endTime time.Time) []UserMealPlannerItem {
	startDate := time.Date(startTime.Year(), startTime.Month(), startTime.Day(), 0, 0, 0, 0, time.UTC)
	endDate := time.Date(endTime.Year(), endTime.Month(), endTime.Day(), 0, 0, 0, 0, time.UTC)
	var rtnMealPlannerItems []UserMealPlannerItem

	for _, item := range items {
		if item.Date.Compare(startDate) != -1 && item.Date.Compare(endDate) != 1 {
			rtnMealPlannerItems = append(rtnMealPlannerItems, item.Normalize())
		}
	}
	slices.SortFunc(rtnMealPlannerItems, func(a, b UserMealPlannerItem) int {
		return a.Date.Compare(b.Date)
	})
	return rtnMealPlannerItems
}
