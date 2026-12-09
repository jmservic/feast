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
