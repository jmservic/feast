package main

import (
	"encoding/json"
	"errors"
	//	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jmservic/feast/internal/constants"
	"github.com/jmservic/feast/internal/database"
	"github.com/jmservic/feast/internal/dto"
	"github.com/shopspring/decimal"
	"net/http"
	"time"
	//"slices"
	// "strconv"
	"strings"
	//	  "sync "*/
)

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

	var mealPlannerItem dto.MealPlannerItem

	switch storedMealPlannerItem.Kind {
	case "user":
		ingredientId := uuid.Nil
		if storedMealPlannerItem.IngredientID != nil {
			ingredientId = *storedMealPlannerItem.IngredientID
		}
		mealPlannerItem = dto.UserMealPlannerItem{
			Id:                 storedMealPlannerItem.ID,
			Date:               storedMealPlannerItem.Date.Time,
			Category:           dto.Category(storedMealPlannerItem.Category),
			Name:               storedMealPlannerItem.Name,
			Fats:               storedMealPlannerItem.Fats,
			Carbohydrates:      storedMealPlannerItem.Carbohydrates,
			Protein:            storedMealPlannerItem.Protein,
			Calories:           storedMealPlannerItem.Calories,
			IngredientId:       ingredientId,
			Brand:              brand,
			UnitType:           dto.Measurement(storedMealPlannerItem.UnitType),
			Amount:             storedMealPlannerItem.Amount,
			ServingsName:       storedMealPlannerItem.ServingsName,
			ServingsAmount:     storedMealPlannerItem.ServingsAmount,
			UserId:             userId,
			Kind:               storedMealPlannerItem.Kind,
			MealPlanInstanceId: mealPlanInstanceId,
			FoodLogId:          foodLogId,
		}
	case "household":
		if storedMealPlannerItem.HouseholdMemberID == nil || storedMealPlannerItem.HouseholdID == nil || storedMealPlannerItem.HouseholdAmount == nil || storedMealPlannerItem.HouseholdAmount.IsZero() {
			respondWithError(w, http.StatusInternalServerError, constants.InvalidHouseholdMealPlannerItem, nil)
		}

		ingredientId := uuid.Nil
		if storedMealPlannerItem.IngredientID != nil {
			ingredientId = *storedMealPlannerItem.IngredientID
		}

		mealPlannerItem = dto.HouseholdMealPlannerItem{
			Id:             storedMealPlannerItem.ID,
			Date:           storedMealPlannerItem.Date.Time,
			Category:       dto.Category(storedMealPlannerItem.Category),
			Name:           storedMealPlannerItem.Name,
			Fats:           storedMealPlannerItem.Fats,
			Carbohydrates:  storedMealPlannerItem.Carbohydrates,
			Protein:        storedMealPlannerItem.Protein,
			Calories:       storedMealPlannerItem.Calories,
			IngredientId:   ingredientId,
			Brand:          brand,
			UnitType:       dto.Measurement(storedMealPlannerItem.UnitType),
			Amount:         storedMealPlannerItem.Amount,
			ServingsName:   storedMealPlannerItem.ServingsName,
			ServingsAmount: storedMealPlannerItem.ServingsAmount,
			UserId:         userId,
			HouseholdId:    *storedMealPlannerItem.HouseholdMemberID,
			HouseholdMembers: []dto.HouseholdMemberAmount{
				{
					Id:     *storedMealPlannerItem.HouseholdMemberID,
					Amount: *storedMealPlannerItem.HouseholdAmount,
				},
			},
			Kind:               storedMealPlannerItem.Kind,
			MealPlanInstanceId: mealPlanInstanceId,
			FoodLogId:          foodLogId,
		}
	default:
		respondWithError(w, http.StatusInternalServerError, constants.UnknownMealPlannerTypeErrStr, nil)
		return
	}

	respondWithJSON(w, http.StatusOK, mealPlannerItem)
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

		ingredientId := uuid.Nil
		if storedMealPlannerItem.IngredientID != nil {
			ingredientId = *storedMealPlannerItem.IngredientID
		}

		var temp dto.MealPlannerItem
		switch storedMealPlannerItem.Kind {
		case "user":
			temp = dto.UserMealPlannerItem{
				Id:                 storedMealPlannerItem.ID,
				Date:               storedMealPlannerItem.Date.Time,
				Category:           dto.Category(storedMealPlannerItem.Category),
				Name:               storedMealPlannerItem.Name,
				Fats:               storedMealPlannerItem.Fats,
				Carbohydrates:      storedMealPlannerItem.Carbohydrates,
				Protein:            storedMealPlannerItem.Protein,
				Calories:           storedMealPlannerItem.Calories,
				IngredientId:       ingredientId,
				Brand:              brand,
				UnitType:           dto.Measurement(storedMealPlannerItem.UnitType),
				Amount:             storedMealPlannerItem.Amount,
				ServingsName:       storedMealPlannerItem.ServingsName,
				ServingsAmount:     storedMealPlannerItem.ServingsAmount,
				UserId:             userId,
				Kind:               storedMealPlannerItem.Kind,
				MealPlanInstanceId: mealPlanInstanceId,
				FoodLogId:          foodLogId,
			}
		case "household":
			if storedMealPlannerItem.HouseholdMemberID == nil || storedMealPlannerItem.HouseholdID == nil || storedMealPlannerItem.HouseholdAmount == nil || storedMealPlannerItem.HouseholdAmount.IsZero() {
				respondWithError(w, http.StatusInternalServerError, constants.InvalidHouseholdMealPlannerItem, nil)
			}
			temp = dto.HouseholdMealPlannerItem{
				Id:             storedMealPlannerItem.ID,
				Date:           storedMealPlannerItem.Date.Time,
				Category:       dto.Category(storedMealPlannerItem.Category),
				Name:           storedMealPlannerItem.Name,
				Fats:           storedMealPlannerItem.Fats,
				Carbohydrates:  storedMealPlannerItem.Carbohydrates,
				Protein:        storedMealPlannerItem.Protein,
				Calories:       storedMealPlannerItem.Calories,
				IngredientId:   ingredientId,
				Brand:          brand,
				UnitType:       dto.Measurement(storedMealPlannerItem.UnitType),
				Amount:         storedMealPlannerItem.Amount,
				ServingsName:   storedMealPlannerItem.ServingsName,
				ServingsAmount: storedMealPlannerItem.ServingsAmount,
				UserId:         userId,
				HouseholdId:    *storedMealPlannerItem.HouseholdMemberID,
				HouseholdMembers: []dto.HouseholdMemberAmount{
					{
						Id:     *storedMealPlannerItem.HouseholdMemberID,
						Amount: *storedMealPlannerItem.HouseholdAmount,
					},
				},
				Kind:               storedMealPlannerItem.Kind,
				MealPlanInstanceId: mealPlanInstanceId,
				FoodLogId:          foodLogId,
			}
		default:
			respondWithError(w, http.StatusInternalServerError, constants.UnknownMealPlannerTypeErrStr, nil)
			return
		}

		mealPlannerItems = append(mealPlannerItems, temp)
	}

	respondWithJSON(w, http.StatusOK, mealPlannerItems)
}

func (cfg apiConfig) handlerCreateUserMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
	kind := strings.ToLower(r.FormValue("kind"))
	var (
		rtnStruct    any
		responseCode int
		errString    string
		err          error
	)
	tx, err := cfg.pool.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, constants.BeginTransactionErrStr, err)
		return
	}
	defer tx.Rollback(r.Context())

	queries := cfg.db.WithTx(tx)
	switch kind {
	case "ingredient":
		rtnStruct, responseCode, errString, err = CreateIngredientUserMealPlannerItem(r, userId, queries)
	case "meal_plan":
		rtnStruct, responseCode, errString, err = CreateMealPlanUserMealPlannerItem(r, userId, queries)
	default:
		respondWithError(w, http.StatusBadRequest, constants.InvalidMealPlannerItemKindErrStr, nil)
		return
	}

	if err != nil {
		respondWithError(w, responseCode, errString, err)
		return
	}

	tx.Commit(r.Context())
	respondWithJSON(w, http.StatusCreated, rtnStruct)
}

func CreateIngredientUserMealPlannerItem(r *http.Request, userId uuid.UUID, db *database.Queries) (dto.MealPlannerItem, int, string, error) {
	itemInfo := struct {
		IngredientId     uuid.UUID       `json:"ingredient_id"`
		Date             time.Time       `json:"date"`
		Category         dto.Category    `json:"category"`
		Amount           decimal.Decimal `json:"amount"`
		ServingsName     string          `json:"servings_name"`
		AmountInServings decimal.Decimal `json:"amount_in_servings"`
	}{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&itemInfo); err != nil {
		return nil, http.StatusInternalServerError, constants.JsonDecodeErrStr, err
	}

	if !itemInfo.Amount.IsPositive() || itemInfo.AmountInServings.IsNegative() {
		return nil, http.StatusBadRequest, constants.InvalidAmountErrStr, errors.New(constants.InvalidAmountErrStr)
	}

	if itemInfo.ServingsName == "" {
		return nil, http.StatusBadRequest, constants.InvalidServingsErrStr, errors.New(constants.InvalidServingsErrStr)
	}

	ingredient, err := db.GetIngredientById(r.Context(), itemInfo.IngredientId)
	if err != nil {
		return nil, mapDbErrorToHttpStatusCode(err), constants.GetIngredientErrStr, err
	}

	date := pgtype.Date{}
	err = date.Scan(itemInfo.Date)
	if err != nil {
		return nil, http.StatusBadRequest, constants.ConvertTimeToDbDateErrStr, err
	}

	storedMealPlannerItem, err := db.CreateUserMealPlannerItem(r.Context(), database.CreateUserMealPlannerItemParams{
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
		return nil, mapDbErrorToHttpStatusCode(err), constants.MealPlannerItemCreationErrStr, err
	}

	var brand string
	if storedMealPlannerItem.Brand != nil {
		brand = *storedMealPlannerItem.Brand
	}

	return dto.UserMealPlannerItem{
		Id:             storedMealPlannerItem.ID,
		Date:           storedMealPlannerItem.Date.Time,
		Category:       dto.Category(storedMealPlannerItem.Category),
		Name:           storedMealPlannerItem.Name,
		Fats:           storedMealPlannerItem.Fats,
		Carbohydrates:  storedMealPlannerItem.Carbohydrates,
		Protein:        storedMealPlannerItem.Protein,
		Calories:       storedMealPlannerItem.Calories,
		Brand:          brand,
		IngredientId:   *storedMealPlannerItem.IngredientID,
		UnitType:       dto.Measurement(storedMealPlannerItem.UnitType),
		Amount:         storedMealPlannerItem.Amount,
		ServingsName:   storedMealPlannerItem.ServingsName,
		ServingsAmount: storedMealPlannerItem.ServingsAmount,
		UserId:         userId,
		Kind:           "user",
	}, http.StatusCreated, "", nil
}

func CreateMealPlanUserMealPlannerItem(r *http.Request, userId uuid.UUID, db *database.Queries) ([]dto.MealPlannerItem, int, string, error) {
	mealPlanInfo := struct {
		MealPlanId uuid.UUID `json:"meal_plan_id"`
		StartDate  time.Time `json:"start_date"`
	}{}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&mealPlanInfo); err != nil {
		return nil, http.StatusInternalServerError, constants.JsonDecodeErrStr, err
	}

	storedMealPlan, err := db.GetMealPlanById(r.Context(), mealPlanInfo.MealPlanId)
	if err != nil {
		return nil, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanErrStr, err
	}

	if storedMealPlan.UserID != userId {
		return nil, http.StatusForbidden, constants.ForbiddenErrStr, errors.New(constants.ForbiddenErrStr)
	}

	mealPlanItems, err := db.GetMealPlanItems(r.Context(), storedMealPlan.ID)
	if err != nil {
		return nil, mapDbErrorToHttpStatusCode(err), constants.GetMealPlanItemsErrStr, err
	}

	mealPlannerItems := make([]dto.MealPlannerItem, 0, len(mealPlanItems))
	instanceId := uuid.New()

	for _, mealPlanItem := range mealPlanItems {

		date := pgtype.Date{}
		err = date.Scan(mealPlanInfo.StartDate.AddDate(0, 0, mealPlanItem.Day))
		if err != nil {
			return nil, http.StatusBadRequest, constants.ConvertTimeToDbDateErrStr, err
		}

		storedMealPlannerItem, err := db.CreateUserMealPlannerItem(r.Context(), database.CreateUserMealPlannerItemParams{
			Name:               mealPlanItem.Name,
			Date:               date,
			Category:           mealPlanItem.Category,
			Fats:               mealPlanItem.Fats,
			Carbohydrates:      mealPlanItem.Carbohydrates,
			Protein:            mealPlanItem.Protein,
			Calories:           mealPlanItem.Calories,
			UnitType:           mealPlanItem.UnitType,
			Brand:              mealPlanItem.Brand,
			IngredientID:       mealPlanItem.IngredientID,
			Amount:             mealPlanItem.Amount,
			ServingsName:       mealPlanItem.ServingsName,
			ServingsAmount:     mealPlanItem.ServingsAmount,
			UserID:             userId,
			MealPlanInstanceID: &instanceId,
		})
		if err != nil {
			return nil, mapDbErrorToHttpStatusCode(err), constants.MealPlanItemCreationErrStr, err
		}

		var brand string
		if storedMealPlannerItem.Brand != nil {
			brand = *storedMealPlannerItem.Brand
		}

		mealPlannerItems = append(mealPlannerItems, dto.UserMealPlannerItem{
			Id:                 storedMealPlannerItem.ID,
			Date:               storedMealPlannerItem.Date.Time,
			Category:           dto.Category(storedMealPlannerItem.Category),
			Name:               storedMealPlannerItem.Name,
			Fats:               storedMealPlannerItem.Fats,
			Carbohydrates:      storedMealPlannerItem.Carbohydrates,
			Protein:            storedMealPlannerItem.Protein,
			Calories:           storedMealPlannerItem.Calories,
			Brand:              brand,
			IngredientId:       *storedMealPlannerItem.IngredientID,
			UnitType:           dto.Measurement(storedMealPlannerItem.UnitType),
			Amount:             storedMealPlannerItem.Amount,
			ServingsName:       storedMealPlannerItem.ServingsName,
			ServingsAmount:     storedMealPlannerItem.ServingsAmount,
			UserId:             userId,
			MealPlanInstanceId: instanceId,
			Kind:               "user",
		})
	}

	return mealPlannerItems, http.StatusCreated, "", nil
}

func (cfg apiConfig) handlerUpdateUserMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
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

	mealPlannerItemUpdateParams := database.UpdateUserMealPlannerItemParams{ID: mealPlannerItemId}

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

		mealPlannerItemUpdateParams.Date = date
	} else {
		mealPlannerItemUpdateParams.Date = storedMealPlannerItem.Date
	}

	if itemUpdateInfo.Category != nil {
		mealPlannerItemUpdateParams.Category = int(*itemUpdateInfo.Category)
	} else {
		mealPlannerItemUpdateParams.Category = storedMealPlannerItem.Category
	}

	if itemUpdateInfo.Amount != nil && itemUpdateInfo.Amount.IsPositive() && *itemUpdateInfo.Amount != storedMealPlannerItem.Amount {
		oldAmount := storedMealPlannerItem.Amount
		newAmount := *itemUpdateInfo.Amount
		mealPlannerItemUpdateParams.Fats = storedMealPlannerItem.Fats.Div(oldAmount).Mul(newAmount)
		mealPlannerItemUpdateParams.Carbohydrates = storedMealPlannerItem.Carbohydrates.Div(oldAmount).Mul(newAmount)
		mealPlannerItemUpdateParams.Protein = storedMealPlannerItem.Protein.Div(oldAmount).Mul(newAmount)
		mealPlannerItemUpdateParams.Calories = storedMealPlannerItem.Calories.Div(oldAmount).Mul(newAmount)
		mealPlannerItemUpdateParams.Amount = newAmount
	} else {
		mealPlannerItemUpdateParams.Fats = storedMealPlannerItem.Fats
		mealPlannerItemUpdateParams.Carbohydrates = storedMealPlannerItem.Carbohydrates
		mealPlannerItemUpdateParams.Protein = storedMealPlannerItem.Protein
		mealPlannerItemUpdateParams.Calories = storedMealPlannerItem.Calories
		mealPlannerItemUpdateParams.Amount = storedMealPlannerItem.Amount
	}

	if itemUpdateInfo.ServingsName != nil && *itemUpdateInfo.ServingsName != "" {
		mealPlannerItemUpdateParams.ServingsName = *itemUpdateInfo.ServingsName
	} else {
		mealPlannerItemUpdateParams.ServingsName = storedMealPlannerItem.ServingsName
	}

	if itemUpdateInfo.AmountInServings != nil && !itemUpdateInfo.AmountInServings.IsNegative() {
		oldServingsAmount := storedMealPlannerItem.Amount
		if oldServingsAmount.IsZero() {
			oldServingsAmount = decimal.NewFromInt(1)
		}
		newServingsAmount := *itemUpdateInfo.AmountInServings
		if newServingsAmount.IsZero() {
			newServingsAmount = decimal.NewFromInt(1)
		}

		mealPlannerItemUpdateParams.Fats = storedMealPlannerItem.Fats.Div(oldServingsAmount).Mul(newServingsAmount)
		mealPlannerItemUpdateParams.Carbohydrates = storedMealPlannerItem.Carbohydrates.Div(oldServingsAmount).Mul(newServingsAmount)
		mealPlannerItemUpdateParams.Protein = storedMealPlannerItem.Protein.Div(oldServingsAmount).Mul(newServingsAmount)
		mealPlannerItemUpdateParams.Calories = storedMealPlannerItem.Calories.Div(oldServingsAmount).Mul(newServingsAmount)
		mealPlannerItemUpdateParams.ServingsAmount = *itemUpdateInfo.AmountInServings
	} else {
		mealPlannerItemUpdateParams.ServingsAmount = storedMealPlannerItem.ServingsAmount
	}

	updatedMealPlannerItem, err := cfg.db.UpdateUserMealPlannerItem(r.Context(), mealPlannerItemUpdateParams)
	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.FoodItemUpdateErrStr, err)
		return
	}

	var (
		brand                                       string
		mealPlanInstanceId, foodLogId, ingredientId uuid.UUID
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

	if storedMealPlannerItem.IngredientID != nil {
		ingredientId = *storedMealPlannerItem.IngredientID
	}

	respondWithJSON(w, http.StatusOK, dto.UserMealPlannerItem{
		Id:                 updatedMealPlannerItem.ID,
		Date:               updatedMealPlannerItem.Date.Time,
		Category:           dto.Category(updatedMealPlannerItem.Category),
		Name:               updatedMealPlannerItem.Name,
		Fats:               updatedMealPlannerItem.Fats,
		Carbohydrates:      updatedMealPlannerItem.Carbohydrates,
		Protein:            updatedMealPlannerItem.Protein,
		Calories:           updatedMealPlannerItem.Calories,
		IngredientId:       ingredientId,
		Brand:              brand,
		Kind:               "user",
		UnitType:           dto.Measurement(updatedMealPlannerItem.UnitType),
		Amount:             updatedMealPlannerItem.Amount,
		ServingsName:       updatedMealPlannerItem.ServingsName,
		ServingsAmount:     updatedMealPlannerItem.ServingsAmount,
		UserId:             userId,
		MealPlanInstanceId: mealPlanInstanceId,
		FoodLogId:          foodLogId,
	})
}

func (cfg apiConfig) handlerDeleteUserMealPlannerItem(w http.ResponseWriter, r *http.Request, userId uuid.UUID) {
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

	err = cfg.db.DeleteUserMealPlannerItem(r.Context(), mealPlannerItemId)

	if err != nil {
		respondWithError(w, mapDbErrorToHttpStatusCode(err), constants.GetFoodItemErrStr, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
