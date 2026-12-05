package dto

import (
	"github.com/google/uuid"
)

type MealPlan struct {
	Id          uuid.UUID      `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	UserId      uuid.UUID      `json:"user_id"`
	Items       []MealPlanItem `json:"items"`
}

type MealPlanKeys string

const (
	MealPlanId          MealPlanKeys = "id"
	MealPlanName        MealPlanKeys = "name"
	MealPlanDescription MealPlanKeys = "description"
	MealPlanItems       MealPlanKeys = "items"
)
