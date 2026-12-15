-- name: CreateUserMealPlannerItem :one
INSERT INTO user_meal_planner (name, date, category, fats, carbohydrates, protein, calories, unit_type, brand, ingredient_id, amount, servings_name, servings_amount, user_id, meal_plan_instance_id, food_log_id)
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
	household_id,
	household_amount,
	household_member_id,
	kind,
	meal_plan_instance_id,
	food_log_id
FROM meal_planner
WHERE id = $1;

-- name: GetUserMealPlannerItemsByRange :many
SELECT 
	mp.id,
	mp.name,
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
	mp.user_id,
	mp.household_id,
	household_amount,
	household_member_id,
	kind,
	meal_plan_instance_id,
	food_log_id
FROM meal_planner mp
LEFT JOIN household_members hm ON mp.household_member_id = hm.id
WHERE date BETWEEN @start_date AND @end_date AND (mp.user_id = @user_id OR  hm.user_id = @user_id)
ORDER BY date ASC;

-- name: UpdateUserMealPlannerItem :one
UPDATE user_meal_planner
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

-- name: DeleteUserMealPlannerItem :exec
DELETE FROM user_meal_planner
WHERE id = $1;
