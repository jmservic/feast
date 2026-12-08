package main

import (
	"encoding/json"
	//"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	//	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jmservic/feast/internal/constants"
	"github.com/jmservic/feast/internal/database"
	"github.com/jmservic/feast/internal/dto"

	//	"github.com/jmservic/feast/internal/dto"
	"net/http"

	"github.com/shopspring/decimal"
	//"time"
	/*"slices"
	"strconv"
	"strings"
	"sync "*/)

func (cfg apiConfig) handlerGetMealPlans(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	storedMealPlans, err := cfg.db.GetMealPlans(r.Context(), userId)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlansErrStr, err)
		return
	}

	mealPlans := make([]dto.MealPlan, 0, len(storedMealPlans))

	for _, mealPlan := range storedMealPlans {
		storedMealPlanItems, err := cfg.db.GetMealPlanItems(r.Context(), mealPlan.ID)
		if err != nil {
			respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanItemsErrStr, err)
			return
		}

		mealPlanItems := make([]dto.MealPlanItem, 0, len(storedMealPlanItems))
		for _, item := range storedMealPlanItems {
			brand := ""
			if item.Brand != nil {
				brand = *item.Brand
			}
			ingredientId := uuid.Nil
			if item.IngredientID != nil {
				ingredientId = *item.IngredientID
			}

			mealPlanItems = append(mealPlanItems, dto.MealPlanItem{
				Id:             item.ID,
				Name:           item.Name,
				Day:            item.Day,
				Category:       item.Category,
				Fats:           item.Fats,
				Carbohydrates:  item.Carbohydrates,
				Protein:        item.Protein,
				Calories:       item.Calories,
				UnitType:       dto.Measurement(item.UnitType),
				Brand:          brand,
				IngredientId:   ingredientId,
				Amount:         item.Amount,
				ServingsName:   item.ServingsName,
				ServingsAmount: item.ServingsAmount,
				MealPlanId:     item.MealPlanID,
			})
		}

		mealPlans = append(mealPlans, dto.MealPlan{
			Id:          mealPlan.ID,
			Name:        mealPlan.Name,
			Description: mealPlan.Description,
			UserId:      mealPlan.UserID,
			Items:       mealPlanItems,
		})
	}

	respondWithJSON(w, http.StatusOK, mealPlans)
}

func (cfg apiConfig) handlerGetMealPlan(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	mealPlanId, err := uuid.Parse(r.PathValue("meal_plan_id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.InvalidUUIDErrStr, err)
		return
	}

	storedMealPlan, err := cfg.db.GetMealPlanById(r.Context(), mealPlanId)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanErrStr, err)
		return
	}

	if storedMealPlan.UserID != userId {
		respondWithError(w, http.StatusForbidden, constants.ForbiddenErrStr, nil)
		return
	}

	storedMealPlanItems, err := cfg.db.GetMealPlanItems(r.Context(), storedMealPlan.ID)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanItemsErrStr, err)
		return
	}

	mealPlanItems := make([]dto.MealPlanItem, 0, len(storedMealPlanItems))
	for _, item := range storedMealPlanItems {
		brand := ""
		if item.Brand != nil {
			brand = *item.Brand
		}

		ingredientId := uuid.Nil
		if item.IngredientID != nil {
			ingredientId = *item.IngredientID
		}

		mealPlanItems = append(mealPlanItems, dto.MealPlanItem{
			Id:             item.ID,
			Name:           item.Name,
			Day:            item.Day,
			Category:       item.Category,
			Fats:           item.Fats,
			Carbohydrates:  item.Carbohydrates,
			Protein:        item.Protein,
			Calories:       item.Calories,
			UnitType:       dto.Measurement(item.UnitType),
			Brand:          brand,
			IngredientId:   ingredientId,
			Amount:         item.Amount,
			ServingsName:   item.ServingsName,
			ServingsAmount: item.ServingsAmount,
			MealPlanId:     item.MealPlanID,
		})
	}

	respondWithJSON(w, http.StatusOK, dto.MealPlan{
		Id:          storedMealPlan.ID,
		Name:        storedMealPlan.Name,
		Description: storedMealPlan.Description,
		UserId:      storedMealPlan.UserID,
		Items:       mealPlanItems,
	})
}

func (cfg apiConfig) handlerCreateMealPlan(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	params := struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Items       []struct {
			IngredientId   uuid.UUID       `json:"ingredient_id"`
			Day            int             `json:"day"`
			Category       int             `json:"category"`
			Amount         decimal.Decimal `json:"amount"`
			ServingsName   string          `json:"servings_name"`
			ServingsAmount decimal.Decimal `json:"servings_amount"`
		} `json:"items"`
	}{}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.JsonDecodeErrStr, err)
		return
	}

	if params.Name == "" {
		respondWithError(w, http.StatusBadRequest, constants.EmptyParameterErrStr, nil)
		return
	}

	// create a repeatable read transaction
	tx, err := cfg.pool.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.BeginTransactionErrStr, err)
		return
	}
	defer tx.Rollback(r.Context())

	queries := cfg.db.WithTx(tx)

	storedMealPlan, err := queries.CreateMealPlan(r.Context(), database.CreateMealPlanParams{
		Name:        params.Name,
		Description: params.Description,
		UserID:      userId,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.MealPlanCreationErrStr, err)
		return
	}

	ingIdMap := map[uuid.UUID]dto.Ingredient{}

	for _, item := range params.Items {
		ingIdMap[item.IngredientId] = dto.Ingredient{}
	}

	ingIds := make([]uuid.UUID, 0, len(ingIdMap))

	for id := range ingIdMap {
		ingIds = append(ingIds, id)
	}

	storedIngredients, err := queries.GetIngredientsByIds(r.Context(), ingIds)

	for _, storedIngredient := range storedIngredients {
		brand := ""
		if storedIngredient.Brand != nil {
			brand = *storedIngredient.Brand
		}

		ingIdMap[storedIngredient.ID] = dto.Ingredient{
			Id:            storedIngredient.ID,
			Name:          storedIngredient.Name,
			Fats:          storedIngredient.Fats,
			Carbohydrates: storedIngredient.Carbohydrates,
			Protein:       storedIngredient.Protein,
			Calories:      storedIngredient.Calories,
			Brand:         brand,
			Amount:        decimal.NewFromInt(1),
			UnitType:      dto.Measurement(storedIngredient.UnitType),
			UserId:        storedIngredient.UserID,
		}
	}

	mealPlanItems := make([]dto.MealPlanItem, 0, len(params.Items))
	for _, item := range params.Items {
		if item.Day <= 0 {
			respondWithError(w, http.StatusBadRequest, constants.InvalidDayErrStr, nil)
			return
		}
		if !item.Amount.IsPositive() {
			respondWithError(w, http.StatusBadRequest, constants.InvalidAmountErrStr, nil)
			return
		}
		if item.ServingsName == "" {
			respondWithError(w, http.StatusBadRequest, constants.InvalidServingsNameErrStr, nil)
			return
		}
		if item.ServingsAmount.IsNegative() {
			respondWithError(w, http.StatusBadRequest, constants.InvalidServingsErrStr, nil)
			return
		}
		ingredient := ingIdMap[item.IngredientId]
		mealPlanItem := dto.MealPlanItem{
			Name:           ingredient.Name,
			Day:            item.Day,
			Category:       item.Category,
			Fats:           ingredient.Fats,
			Carbohydrates:  ingredient.Carbohydrates,
			Protein:        ingredient.Protein,
			Calories:       ingredient.Calories,
			UnitType:       ingredient.UnitType,
			Brand:          ingredient.Brand,
			IngredientId:   item.IngredientId,
			Amount:         item.Amount,
			ServingsName:   item.ServingsName,
			ServingsAmount: item.ServingsAmount,
		}
		mealPlanItems = append(mealPlanItems, mealPlanItem)
	}

	err = queries.CreateUpdateMealPlanItems(r.Context(), database.CreateUpdateMealPlanItemsParams{
		MealPlanID:    storedMealPlan.ID,
		MealPlanItems: mealPlanItems,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.MealPlanItemCreationErrStr, err)
		return
	}

	storedMealPlanItems, err := queries.GetMealPlanItems(r.Context(), storedMealPlan.ID)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanItemsErrStr, err)
		return
	}

	mealPlanItems = make([]dto.MealPlanItem, 0, len(storedMealPlanItems))
	for _, item := range storedMealPlanItems {
		brand := ""
		if item.Brand != nil {
			brand = *item.Brand
		}
		ingredientId := uuid.Nil
		if item.IngredientID != nil {
			ingredientId = *item.IngredientID
		}
		mealPlanItems = append(mealPlanItems, dto.MealPlanItem{
			Id:             item.ID,
			Name:           item.Name,
			Day:            item.Day,
			Category:       item.Category,
			Fats:           item.Fats,
			Carbohydrates:  item.Carbohydrates,
			Protein:        item.Protein,
			Calories:       item.Calories,
			UnitType:       dto.Measurement(item.UnitType),
			Brand:          brand,
			IngredientId:   ingredientId,
			Amount:         item.Amount,
			ServingsName:   item.ServingsName,
			ServingsAmount: item.ServingsAmount,
			MealPlanId:     item.MealPlanID,
		})
	}

	tx.Commit(r.Context())

	respondWithJSON(w, http.StatusCreated, dto.MealPlan{
		Id:          storedMealPlan.ID,
		Name:        storedMealPlan.Name,
		Description: storedMealPlan.Description,
		UserId:      storedMealPlan.UserID,
		Items:       mealPlanItems,
	})
}

func (cfg apiConfig) handlerUpdateMealPlan(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	mealPlanId, err := uuid.Parse(r.PathValue("meal_plan_id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.InvalidUUIDErrStr, err)
		return
	}

	storedMealPlan, err := cfg.db.GetMealPlanById(r.Context(), mealPlanId)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanErrStr, err)
		return
	}

	if storedMealPlan.UserID != userId {
		respondWithError(w, http.StatusForbidden, constants.ForbiddenErrStr, nil)
		return
	}

	params := struct {
		Name         *string            `json:"name"`
		Description  *string            `json:"description"`
		Items        []dto.MealPlanItem `json:"items"`
		RemovedItems []uuid.UUID        `json:"removed_items"`
	}{}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.JsonDecodeErrStr, err)
		return
	}

	updateMealPlanParams := database.UpdateMealPlanParams{ID: mealPlanId}

	if params.Name != nil && *params.Name != "" {
		updateMealPlanParams.Name = *params.Name
	} else {
		updateMealPlanParams.Name = storedMealPlan.Name
	}

	if params.Description != nil {
		updateMealPlanParams.Description = *params.Description
	} else {
		updateMealPlanParams.Description = storedMealPlan.Description
	}

	storedMealPlanItems, err := cfg.db.GetMealPlanItems(r.Context(), storedMealPlan.ID)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanItemsErrStr, err)
		return
	}

	storedMealPlanItemsMap := make(map[uuid.UUID]database.MealPlanItem, len(storedMealPlanItems))
	ingIdMap := map[uuid.UUID]dto.Ingredient{}
	mealPlanItems := make([]dto.MealPlanItem, 0, len(params.Items))

	for _, mealPlanItem := range storedMealPlanItems {
		storedMealPlanItemsMap[mealPlanItem.ID] = mealPlanItem
	}

	for _, mealPlanItem := range params.Items {
		if mealPlanItem.Day <= 0 {
			respondWithError(w, http.StatusBadRequest, constants.InvalidDayErrStr, nil)
			return
		}
		if !mealPlanItem.Amount.IsPositive() {
			respondWithError(w, http.StatusBadRequest, constants.InvalidAmountErrStr, nil)
			return
		}
		if mealPlanItem.ServingsName == "" {
			respondWithError(w, http.StatusBadRequest, constants.InvalidServingsNameErrStr, nil)
			return
		}
		if mealPlanItem.ServingsAmount.IsNegative() {
			respondWithError(w, http.StatusBadRequest, constants.InvalidServingsErrStr, nil)
			return
		}

		if storedMealPlanItem, ok := storedMealPlanItemsMap[mealPlanItem.Id]; ok {
			//Can only update the day, category, amount, and servngs information

			brand := ""
			if storedMealPlanItem.Brand != nil {
				brand = *storedMealPlanItem.Brand
			}
			ingredientId := uuid.Nil
			if storedMealPlanItem.IngredientID != nil {
				ingredientId = *storedMealPlanItem.IngredientID
			}
			mealPlanItems = append(mealPlanItems, dto.MealPlanItem{
				Id:             storedMealPlanItem.ID,
				Name:           storedMealPlanItem.Name,
				Day:            mealPlanItem.Day,
				Category:       mealPlanItem.Category,
				Fats:           storedMealPlanItem.Fats,
				Carbohydrates:  storedMealPlanItem.Carbohydrates,
				Protein:        storedMealPlanItem.Protein,
				Calories:       storedMealPlanItem.Calories,
				UnitType:       dto.Measurement(storedMealPlanItem.UnitType),
				Brand:          brand,
				IngredientId:   ingredientId,
				Amount:         mealPlanItem.Amount,
				ServingsName:   mealPlanItem.ServingsName,
				ServingsAmount: mealPlanItem.ServingsAmount,
			})
		} else {
			var ingredient dto.Ingredient
			ingredient, found := ingIdMap[mealPlanItem.IngredientId]

			if !found {
				storedIngredient, err := cfg.db.GetIngredientById(r.Context(), mealPlanItem.IngredientId)
				if err != nil {
					respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetIngredientErrStr, err)
					return
				}

				brand := ""
				if storedIngredient.Brand != nil {
					brand = *storedIngredient.Brand
				}

				ingredient = dto.Ingredient{
					Id:            storedIngredient.ID,
					Name:          storedIngredient.Name,
					Fats:          storedIngredient.Fats,
					Carbohydrates: storedIngredient.Carbohydrates,
					Protein:       storedIngredient.Protein,
					Calories:      storedIngredient.Calories,
					Brand:         brand,
					UserId:        storedIngredient.UserID,
					Amount:        decimal.NewFromInt(1),
					UnitType:      dto.Measurement(storedIngredient.UnitType),
				}

				ingIdMap[ingredient.Id] = ingredient
			}

			mealPlanItems = append(mealPlanItems, dto.MealPlanItem{
				Name:           ingredient.Name,
				Day:            mealPlanItem.Day,
				Category:       mealPlanItem.Category,
				Fats:           ingredient.Fats,
				Carbohydrates:  ingredient.Carbohydrates,
				Protein:        ingredient.Protein,
				Calories:       ingredient.Calories,
				UnitType:       ingredient.UnitType,
				Brand:          ingredient.Brand,
				IngredientId:   ingredient.Id,
				Amount:         mealPlanItem.Amount,
				ServingsName:   mealPlanItem.ServingsName,
				ServingsAmount: mealPlanItem.ServingsAmount,
			})
		}
	}

	// create a repeatable read transaction
	tx, err := cfg.pool.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.BeginTransactionErrStr, err)
		return
	}
	defer tx.Rollback(r.Context())

	queries := cfg.db.WithTx(tx)

	updatedMealPlan, err := queries.UpdateMealPlan(r.Context(), updateMealPlanParams)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.MealPlanUpdateErrStr, err)
		return
	}

	err = queries.CreateUpdateMealPlanItems(r.Context(), database.CreateUpdateMealPlanItemsParams{
		MealPlanID:    mealPlanId,
		MealPlanItems: mealPlanItems,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.MealPlanItemCreationErrStr, err)
		return
	}

	err = queries.DeleteMealPlanItemsById(r.Context(), database.DeleteMealPlanItemsByIdParams{
		Ids:    params.RemovedItems,
		UserID: userId,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.MealPlanItemDeleteErrStr, err)
		return
	}

	updatedMealPlanItems, err := queries.GetMealPlanItems(r.Context(), storedMealPlan.ID)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanItemsErrStr, err)
		return
	}

	tx.Commit(r.Context())

	rtnMealPlanItems := make([]dto.MealPlanItem, 0, len(updatedMealPlanItems))
	for _, item := range updatedMealPlanItems {
		brand := ""
		if item.Brand != nil {
			brand = *item.Brand
		}
		ingredientId := uuid.Nil
		if item.IngredientID != nil {
			ingredientId = *item.IngredientID
		}
		rtnMealPlanItems = append(rtnMealPlanItems, dto.MealPlanItem{
			Id:             item.ID,
			Name:           item.Name,
			Day:            item.Day,
			Category:       item.Category,
			Fats:           item.Fats,
			Carbohydrates:  item.Carbohydrates,
			Protein:        item.Protein,
			Calories:       item.Calories,
			UnitType:       dto.Measurement(item.UnitType),
			Brand:          brand,
			IngredientId:   ingredientId,
			Amount:         item.Amount,
			ServingsName:   item.ServingsName,
			ServingsAmount: item.ServingsAmount,
			MealPlanId:     item.MealPlanID,
		})
	}

	respondWithJSON(w, http.StatusOK, dto.MealPlan{
		Id:          updatedMealPlan.ID,
		Name:        updatedMealPlan.Name,
		Description: updatedMealPlan.Description,
		UserId:      updatedMealPlan.UserID,
		Items:       rtnMealPlanItems,
	})
}

func (cfg apiConfig) handlerDeleteMealPlan(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	mealPlanId, err := uuid.Parse(r.PathValue("meal_plan_id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, constants.InvalidUUIDErrStr, err)
		return
	}

	storedMealPlan, err := cfg.db.GetMealPlanById(r.Context(), mealPlanId)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanErrStr, err)
		return
	}

	if storedMealPlan.UserID != userId {
		respondWithError(w, http.StatusForbidden, constants.ForbiddenErrStr, nil)
		return
	}

	err = cfg.db.DeleteMealPlanById(r.Context(), database.DeleteMealPlanByIdParams{
		ID:     mealPlanId,
		UserID: userId,
	})

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.DeleteMealPlanErrStr, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
