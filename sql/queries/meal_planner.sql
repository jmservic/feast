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
