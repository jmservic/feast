package main

import (
	//	"encoding/json"
	//	"fmt"
	"github.com/google/uuid"
	"github.com/jmservic/feast/internal/constants"
	//"github.com/jackc/pgx/v5"
	/*	"github.com/jackc/pgx/v5/pgtype"
		"github.com/jmservic/feast/internal/database" */
	"github.com/jmservic/feast/internal/dto"
	//"github.com/shopspring/decimal"
	"net/http"
	//"time"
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
}

func (cfg apiConfig) handlerCreateMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {

}

func (cfg apiConfig) handlerUpdateMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {

}

func (cfg apiConfig) handlerDeleteMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {

}
