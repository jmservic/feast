-- name: CreateMealPlannerItem :one
INSERT INTO meal_planner (name, date, category, fats, carbohydrates, protein, calories, unit_type, brand, ingredient_id, amount, servings_name, servings_amount, user_id, meal_plan_instance_id, food_log_id)
VALUES (
	$1,
	$2,
	$3,
	$4,
	$5,
	$6,
	$7,
	$8,
	$9,
	$10,
	$11,
	$12,
	$13,
	$14,
	$15,
	$16
)
RETURNING *;

-- name: GetMealPlannerItemById :one
SELECT 
	id,
	name,
	date,
	category,
	fats,
	carbohydrates,
	protein,
	calories,
	unit_type,
	brand,
	ingredient_id,
	amount,
	servings_name,
	servings_amount,
	user_id,
	meal_plan_instance_id,
	food_log_id
FROM meal_planner
WHERE id = $1;

-- name: GetUserMealPlannerItemsByRange :many
SELECT *
FROM meal_planner
WHERE date BETWEEN @start_date and @end_date AND user_id = @user_id
ORDER BY date ASC;

-- name: UpdateMealPlannerItem :one
UPDATE meal_planner
SET
	date = $2,
	category = $3,
	fats = $4,
	carbohydrates = $5,
	protein = $6,
	calories = $7,
	amount = $8,
	servings_name = $9,
	servings_amount = $10
WHERE id = $1 
RETURNING *;

-- name: DeleteMealPlannerItem :exec
DELETE FROM meal_planner
WHERE id = $1;
