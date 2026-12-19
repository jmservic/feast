package dto

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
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

type MealPlannerItemKind string

const (
	IngredientKind MealPlannerItemKind = "ingredient"
	MealPlanKind   MealPlannerItemKind = "meal_plan"
)

type UserMealPlannerItemKeys string

const (
	UserMealPlannerItemId                 UserMealPlannerItemKeys = "id"
	UserMealPlannerItemName               UserMealPlannerItemKeys = "name"
	UserMealPlannerItemDate               UserMealPlannerItemKeys = "date"
	UserMealPlannerItemCategory           UserMealPlannerItemKeys = "category"
	UserMealPlannerItemFats               UserMealPlannerItemKeys = "fats"
	UserMealPlannerItemCarbohydrates      UserMealPlannerItemKeys = "carbohydrates"
	UserMealPlannerItemProtein            UserMealPlannerItemKeys = "protein"
	UserMealPlannerItemCalories           UserMealPlannerItemKeys = "calories"
	UserMealPlannerItemUnitType           UserMealPlannerItemKeys = "unit_type"
	UserMealPlannerItemBrand              UserMealPlannerItemKeys = "brand"
	UserMealPlannerItemIngredientId       UserMealPlannerItemKeys = "ingredient_id"
	UserMealPlannerItemAmount             UserMealPlannerItemKeys = "amount"
	UserMealPlannerItemServingsName       UserMealPlannerItemKeys = "servings_name"
	UserMealPlannerItemServingsAmount     UserMealPlannerItemKeys = "servings_amount"
	UserMealPlannerItemUserId             UserMealPlannerItemKeys = "user_id"
	UserMealPlannerItemKind               UserMealPlannerItemKeys = "kind"
	UserMealPlannerItemMealPlanInstanceId UserMealPlannerItemKeys = "meal_plan_instance_id"
	UserMealPlannerItemFoodLogId          UserMealPlannerItemKeys = "food_log_id"
	UserMealPlannerItemMealPlanId         UserMealPlannerItemKeys = "meal_plan_id"
	UserMealPlannerItemMealPlanStartDate  UserMealPlannerItemKeys = "start_date"
)

type HouseholdMealPlannerItemKeys string

const ()
