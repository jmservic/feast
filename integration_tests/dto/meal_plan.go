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
	MealPlanId           MealPlanKeys = "id"
	MealPlanName         MealPlanKeys = "name"
	MealPlanDescription  MealPlanKeys = "description"
	MealPlanItems        MealPlanKeys = "items"
	MealPlanRemovedItems MealPlanKeys = "removed_items"
)

func (mP MealPlan) UpdateClone(updates map[string]any) MealPlan {
	for key, value := range updates {
		mealPlanKey := MealPlanKeys(key)
		switch mealPlanKey {
		case MealPlanName:
			newName := value.(string)
			if newName != "" {
				mP.Name = newName
			}
		case MealPlanDescription:
			mP.Description = value.(string)
		case MealPlanItems:
			updatedItems := value.([]MealPlanItem)
			for _, updatedItem := range updatedItems {

				for index, item := range mP.Items {

				}
			}

		case MealPlanRemovedItems:
		}
	}

	return mP
}

func (mP MealPlan) Normalize() MealPlan {
	return mP
}
