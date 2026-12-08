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
				itemIndex := -1
				if updatedItem.Id != uuid.Nil {
					for index, item := range mP.Items {
						if item.Id == updatedItem.Id {
							itemIndex = index
							break
						}
					}
				}
				if itemIndex == -1 {
					//New item
					updatedItem.MealPlanId = mP.Id
					mP.Items = append(mP.Items, updatedItem)
				} else {
					mP.Items[itemIndex] = mP.Items[itemIndex].UpdateClone(map[string]any{
						string(MealPlanItemDay):            updatedItem.Day,
						string(MealPlanItemCategory):       updatedItem.Category,
						string(MealPlanItemAmount):         updatedItem.Amount,
						string(MealPlanItemServingsName):   updatedItem.ServingsName,
						string(MealPlanItemServingsAmount): updatedItem.ServingsAmount,
					})
				}
			}

		case MealPlanRemovedItems:
			removedItems := value.([]uuid.UUID)
			for _, id := range removedItems {
				index := -1
				for i, item := range mP.Items {
					if item.Id == id {
						index = i
						break
					}
				}
				if index != -1 {
					mP.Items = append(mP.Items[:index], mP.Items[index+1:]...)
				}
			}
		}
	}

	return mP
}

func (mP MealPlan) Normalize() MealPlan {
	for i, item := range mP.Items {
		temp := item.Normalize()
		temp.Id = uuid.Nil
		mP.Items[i] = temp
	}
	return mP
}
