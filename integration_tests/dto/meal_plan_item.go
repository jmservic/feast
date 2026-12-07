package dto

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type MealPlanItem struct {
	Id             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	Day            int             `json:"day"`
	Category       Category        `json:"category"`
	Fats           decimal.Decimal `json:"fats"`
	Carbohydrates  decimal.Decimal `json:"carbohydrates"`
	Protein        decimal.Decimal `json:"protein"`
	Calories       decimal.Decimal `json:"calories"`
	UnitType       Measurement     `json:"unit_type"`
	Brand          string          `json:"brand"`
	IngredientId   uuid.UUID       `json:"ingredient_id"`
	Amount         decimal.Decimal `json:"amount"`
	ServingsName   string          `json:"servings_name"`
	ServingsAmount decimal.Decimal `json:"servings_amount"`
	MealPlanId     uuid.UUID       `json:"meal_plan_id"`
}

type MealPlanItemKeys string

const (
	MealPlanItemId             MealPlanItemKeys = "id"
	MealPlanItemName           MealPlanItemKeys = "name"
	MealPlanItemDay            MealPlanItemKeys = "day"
	MealPlanItemCategory       MealPlanItemKeys = "category"
	MealPlanItemFats           MealPlanItemKeys = "fats"
	MealPlanItemCarbohydrates  MealPlanItemKeys = "carbohydrates"
	MealPlanItemProtein        MealPlanItemKeys = "protein"
	MealPlanItemCalories       MealPlanItemKeys = "calories"
	MealPlanItemUnitType       MealPlanItemKeys = "unit_type"
	MealPlanItemBrand          MealPlanItemKeys = "brand"
	MealPlanItemIngredientId   MealPlanItemKeys = "ingredient_id"
	MealPlanItemAmount         MealPlanItemKeys = "amount"
	MealPlanItemServingsName   MealPlanItemKeys = "servings_name"
	MealPlanItemServingsAmount MealPlanItemKeys = "servings_amount"
	MealPlanItemMealPlanId     MealPlanItemKeys = "meal_plan_id"
)

func (mPI MealPlanItem) Normalize() MealPlanItem {
	mPI.Fats = mPI.Fats.Normalize()
	mPI.Carbohydrates = mPI.Carbohydrates.Normalize()
	mPI.Protein = mPI.Protein.Normalize()
	mPI.Calories = mPI.Calories.Normalize()
	mPI.Amount = mPI.Amount.Normalize()
	mPI.ServingsAmount = mPI.ServingsAmount.Normalize()
	return mPI
}

func (mPI MealPlanItem) UpdateClone(map[string]any) MealPlanItem {
	return mPI
}
