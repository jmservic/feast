-- name: CreateMealPlan :one
INSERT INTO meal_plans (name, description, user_id)
VALUES (
	$1,
	$2,
	$3
) RETURNING *;

-- name: UpdateMealPlan :one
UPDATE meal_plans
SET
	name = $2,
	description = $3
WHERE id = $1
RETURNING *;

-- name: GetMealPlanById :one
SELECT
	id,
	name,
	description,
	user_id
FROM meal_plans
WHERE id = $1;

-- name: GetMealPlans :many
SELECT
	id,
	name,
	description,
	user_id
FROM meal_plans
WHERE user_id = $1;

-- name: DeleteMealPlanById :exec
DELETE FROM meal_plans
WHERE id = $1 AND user_id = $2;

-- name: CreateUpdateMealPlanItems :exec
CALL create_update_meal_plan_items(@meal_plan_id, @meal_plan_items::meal_plan_item[]);

-- name: GetMealPlanItems :many
SELECT
	id,
	name,
	day,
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
	meal_plan_id
FROM meal_plan_items
WHERE meal_plan_id = $1
ORDER BY day;

-- name: DeleteMealPlanItemsById :exec
DELETE FROM meal_plan_items mpi
USING meal_plans mp
WHERE mp.id = meal_plan_items.meal_plan_id AND 
id = ANY(@ids::uuid[]) AND mp.user_id = @user_id;

