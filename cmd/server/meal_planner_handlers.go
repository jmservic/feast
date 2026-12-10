package main

import (
	"encoding/json"
	//	"fmt"
	"github.com/google/uuid"
	"github.com/jmservic/feast/internal/constants"
	//"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jmservic/feast/internal/database"
	"github.com/jmservic/feast/internal/dto"
	"github.com/shopspring/decimal"
	"net/http"
	"time"
	/*"slices"
	  "strconv"
	  "strings"
	  "sync "*/)

func (cfg apiConfig) handlerGetMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	mealPlannerItemId, err := uuid.Parse(r.PathValue("meal_planner_item_id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.InvalidUUIDErrStr, err)
		return
	}

	storedMealPlannerItem, err := cfg.db.GetMealPlannerItemById(r.Context(), mealPlannerItemId)

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlannerItemErrStr, err)
		return
	}

	if storedMealPlannerItem.UserID != userId {
		respondWithError(w, http.StatusForbidden, constants.NotAuthorizedErrStr, nil)
		return
	}

	var (
		brand                         string
		mealPlanInstanceId, foodLogId uuid.UUID
	)
	if storedMealPlannerItem.Brand != nil {
		brand = *storedMealPlannerItem.Brand
	}

	if storedMealPlannerItem.MealPlanInstanceID != nil {
		mealPlanInstanceId = *storedMealPlannerItem.MealPlanInstanceID
	}

	if storedMealPlannerItem.FoodLogID != nil {
		foodLogId = *storedMealPlannerItem.FoodLogID
	}

	respondWithJSON(w, http.StatusOK, dto.MealPlannerItem{
		Id:                 storedMealPlannerItem.ID,
		Date:               storedMealPlannerItem.Date.Time,
		Category:           dto.Category(storedMealPlannerItem.Category),
		Name:               storedMealPlannerItem.Name,
		Fats:               storedMealPlannerItem.Fats,
		Carbohydrates:      storedMealPlannerItem.Carbohydrates,
		Protein:            storedMealPlannerItem.Protein,
		Calories:           storedMealPlannerItem.Calories,
		Brand:              brand,
		UnitType:           dto.Measurement(storedMealPlannerItem.UnitType),
		Amount:             storedMealPlannerItem.Amount,
		ServingsName:       storedMealPlannerItem.ServingsName,
		ServingsAmount:     storedMealPlannerItem.ServingsAmount,
		UserId:             userId,
		MealPlanInstanceId: mealPlanInstanceId,
		FoodLogId:          foodLogId,
	})

}

func (cfg apiConfig) handlerGetMealPlannerItems(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	start := r.FormValue("start")
	end := r.FormValue("end")

	startDate := pgtype.Date{}
	err := startDate.Scan(start)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.ConvertTimeToDbDateErrStr, err)
		return
	}

	endDate := startDate
	if end != "" {
		err = endDate.Scan(end)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, constants.ConvertTimeToDbDateErrStr, err)
			return
		}
	}

	if startDate.Time.Compare(endDate.Time) == 1 {
		respondWithError(w, http.StatusBadRequest, constants.DateRangeErrStr, nil)
		return
	}

	storedMealPlannerItems, err := cfg.db.GetUserMealPlannerItemsByRange(r.Context(), database.GetUserMealPlannerItemsByRangeParams{
		StartDate: startDate,
		EndDate:   endDate,
		UserID:    userId,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlannerItemErrStr, err)
		return
	}

	mealPlannerItems := make([]dto.MealPlannerItem, 0, len(storedMealPlannerItems))
	for _, storedMealPlannerItem := range storedMealPlannerItems {
		var (
			brand                         string
			mealPlanInstanceId, foodLogId uuid.UUID
		)
		if storedMealPlannerItem.Brand != nil {
			brand = *storedMealPlannerItem.Brand
		}

		if storedMealPlannerItem.MealPlanInstanceID != nil {
			mealPlanInstanceId = *storedMealPlannerItem.MealPlanInstanceID
		}

		if storedMealPlannerItem.FoodLogID != nil {
			foodLogId = *storedMealPlannerItem.FoodLogID
		}
		temp := dto.MealPlannerItem{
			Id:                 storedMealPlannerItem.ID,
			Date:               storedMealPlannerItem.Date.Time,
			Category:           dto.Category(storedMealPlannerItem.Category),
			Name:               storedMealPlannerItem.Name,
			Fats:               storedMealPlannerItem.Fats,
			Carbohydrates:      storedMealPlannerItem.Carbohydrates,
			Protein:            storedMealPlannerItem.Protein,
			Calories:           storedMealPlannerItem.Calories,
			Brand:              brand,
			UnitType:           dto.Measurement(storedMealPlannerItem.UnitType),
			Amount:             storedMealPlannerItem.Amount,
			ServingsName:       storedMealPlannerItem.ServingsName,
			ServingsAmount:     storedMealPlannerItem.ServingsAmount,
			UserId:             userId,
			MealPlanInstanceId: mealPlanInstanceId,
			FoodLogId:          foodLogId,
		}
		mealPlannerItems = append(mealPlannerItems, temp)
	}

	respondWithJSON(w, http.StatusOK, mealPlannerItems)
}

func (cfg apiConfig) handlerCreateMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	itemInfo := struct {
		Id               uuid.UUID       `json:"id"`
		Date             time.Time       `json:"date"`
		Category         dto.Category    `json:"category"`
		Amount           decimal.Decimal `json:"amount"`
		ServingsName     string          `json:"servings_name"`
		AmountInServings decimal.Decimal `json:"amount_in_servings"`
	}{}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&itemInfo); err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.JsonDecodeErrStr, err)
		return
	}

	if !itemInfo.Amount.IsPositive() || itemInfo.AmountInServings.IsNegative() {
		respondWithError(w, http.StatusBadRequest, constants.InvalidAmountErrStr, nil)
		return
	}

	if itemInfo.ServingsName == "" {
		respondWithError(w, http.StatusBadRequest, constants.InvalidServingsErrStr, nil)
		return
	}

	ingredient, err := cfg.db.GetIngredientById(r.Context(), itemInfo.Id)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetIngredientErrStr, err)
		return
	}
	date := pgtype.Date{}
	err = date.Scan(itemInfo.Date)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.ConvertTimeToDbDateErrStr, err)
		return
	}

	storedMealPlannerItem, err := cfg.db.CreateMealPlannerItem(r.Context(), database.CreateMealPlannerItemParams{
		Name:           ingredient.Name,
		Date:           date,
		Category:       int(itemInfo.Category),
		Fats:           ingredient.Fats.Mul(itemInfo.Amount),
		Carbohydrates:  ingredient.Carbohydrates.Mul(itemInfo.Amount),
		Protein:        ingredient.Protein.Mul(itemInfo.Amount),
		Calories:       ingredient.Calories.Mul(itemInfo.Amount),
		UnitType:       ingredient.UnitType,
		Brand:          ingredient.Brand,
		IngredientID:   &ingredient.ID,
		Amount:         itemInfo.Amount,
		ServingsName:   itemInfo.ServingsName,
		ServingsAmount: itemInfo.AmountInServings,
		UserID:         userId,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.MealPlannerItemCreationErrStr, err)
		return
	}

	var brand string
	if storedMealPlannerItem.Brand != nil {
		brand = *storedMealPlannerItem.Brand
	}

	respondWithJSON(w, http.StatusCreated, dto.MealPlannerItem{
		Id:             storedMealPlannerItem.ID,
		Date:           storedMealPlannerItem.Date.Time,
		Category:       dto.Category(storedMealPlannerItem.Category),
		Name:           storedMealPlannerItem.Name,
		Fats:           storedMealPlannerItem.Fats,
		Carbohydrates:  storedMealPlannerItem.Carbohydrates,
		Protein:        storedMealPlannerItem.Protein,
		Calories:       storedMealPlannerItem.Calories,
		Brand:          brand,
		UnitType:       dto.Measurement(storedMealPlannerItem.UnitType),
		Amount:         storedMealPlannerItem.Amount,
		ServingsName:   storedMealPlannerItem.ServingsName,
		ServingsAmount: storedMealPlannerItem.ServingsAmount,
		UserId:         userId,
	})
}

func (cfg apiConfig) handlerUpdateMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	mealPlannerItemId, err := uuid.Parse(r.PathValue("meal_planner_item_id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.InvalidUUIDErrStr, err)
		return
	}

	storedMealPlannerItem, err := cfg.db.GetMealPlannerItemById(r.Context(), mealPlannerItemId)

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlannerItemErrStr, err)
		return
	}

	if storedMealPlannerItem.UserID != userId {
		respondWithError(w, http.StatusForbidden, constants.NotAuthorizedErrStr, nil)
		return
	}

	itemUpdateInfo := struct {
		Date             *time.Time       `json:"date"`
		Category         *dto.Category    `json:"category"`
		Amount           *decimal.Decimal `json:"amount"`
		ServingsName     *string          `json:"servings_name"`
		AmountInServings *decimal.Decimal `json:"amount_in_servings"`
	}{}

	mealPlannerUpdateParams := database.UpdateMealPlanParams{ID: mealPlannerItemId}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&itemUpdateInfo); err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.JsonDecodeErrStr, err)
		return
	}

	if itemUpdateInfo.Date != nil {
		date := pgtype.Date{}
		err = date.Scan(*itemUpdateInfo.Date)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, constants.ConvertTimeToDbDateErrStr, err)
			return
		}

		foodItemUpdateParams.Date = date
	} else {
		foodItemUpdateParams.Date = storedFoodItem.Date
	}

	if itemUpdateInfo.Category != nil {
		foodItemUpdateParams.Category = int(*itemUpdateInfo.Category)
	} else {
		foodItemUpdateParams.Category = storedFoodItem.Category
	}

	if itemUpdateInfo.Amount != nil && itemUpdateInfo.Amount.IsPositive() && *itemUpdateInfo.Amount != storedFoodItem.Amount {
		oldAmount := storedFoodItem.Amount
		newAmount := *itemUpdateInfo.Amount
		foodItemUpdateParams.Fats = storedFoodItem.Fats.Div(oldAmount).Mul(newAmount)
		foodItemUpdateParams.Carbohydrates = storedFoodItem.Carbohydrates.Div(oldAmount).Mul(newAmount)
		foodItemUpdateParams.Protein = storedFoodItem.Protein.Div(oldAmount).Mul(newAmount)
		foodItemUpdateParams.Calories = storedFoodItem.Calories.Div(oldAmount).Mul(newAmount)
		foodItemUpdateParams.Amount = newAmount
	} else {
		foodItemUpdateParams.Fats = storedFoodItem.Fats
		foodItemUpdateParams.Carbohydrates = storedFoodItem.Carbohydrates
		foodItemUpdateParams.Protein = storedFoodItem.Protein
		foodItemUpdateParams.Calories = storedFoodItem.Calories
		foodItemUpdateParams.Amount = storedFoodItem.Amount
	}

	if itemUpdateInfo.ServingsName != nil && *itemUpdateInfo.ServingsName != "" {
		foodItemUpdateParams.ServingsName = *itemUpdateInfo.ServingsName
	} else {
		foodItemUpdateParams.ServingsName = storedFoodItem.ServingsName
	}

	if itemUpdateInfo.AmountInServings != nil && !itemUpdateInfo.AmountInServings.IsNegative() {
		foodItemUpdateParams.ServingsAmount = *itemUpdateInfo.AmountInServings
	} else {
		foodItemUpdateParams.ServingsAmount = storedFoodItem.ServingsAmount
	}

	updatedFoodItem, err := cfg.db.UpdateFoodItem(r.Context(), foodItemUpdateParams)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.FoodItemUpdateErrStr, err)
		return
	}

	brand := ""
	if updatedFoodItem.Brand != nil {
		brand = *updatedFoodItem.Brand
	}

	respondWithJSON(w, http.StatusOK, dto.FoodItem{
		Id:             updatedFoodItem.ID,
		Date:           updatedFoodItem.Date.Time,
		Category:       dto.Category(updatedFoodItem.Category),
		Name:           updatedFoodItem.Name,
		Fats:           updatedFoodItem.Fats,
		Carbohydrates:  updatedFoodItem.Carbohydrates,
		Protein:        updatedFoodItem.Protein,
		Calories:       updatedFoodItem.Calories,
		Brand:          brand,
		UnitType:       dto.Measurement(updatedFoodItem.UnitType),
		Amount:         updatedFoodItem.Amount,
		ServingsName:   updatedFoodItem.ServingsName,
		ServingsAmount: updatedFoodItem.ServingsAmount,
		UserId:         userId,
	})

}

func (cfg apiConfig) handlerDeleteMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {

}
