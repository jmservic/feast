-- +goose Up

CREATE TABLE meal_plans (
	id uuid PRIMARY KEY DEFAULT uuidv7(),
	name text NOT NULL,
	description text NOT NULL,
	user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE
);

CREATE TABLE meal_plan_items (
	id uuid PRIMARY KEY DEFAULT uuidv7(),
	name text NOT NULL,
	day int NOT NULL,
	category int REFERENCES food_categories (id) ON DELETE SET NULL,
	fats numeric(26, 16) NOT NULL,
	carbohydrates numeric(26, 16) NOT NULL,
	protein numeric(26, 16) NOT NULL,
	calories numeric(26, 16) NOT NULL,
	unit_type boolean NOT NULL, -- weight vs volume
	brand text,
	ingredient_id uuid REFERENCES ingredients (id) ON DELETE SET NULL,
	amount decimal NOT NULL, --total amount
	servings_name text NOT NULL,
	servings_amount decimal NOT NULL,
	meal_plan_id uuid NOT NULL REFERENCES meal_plans (id) ON DELETE CASCADE
);

CREATE TYPE meal_plan_item AS (
	id uuid,
	name text,
	day int,
	category int,
	fats numeric(26, 16),
	carbohydrates numeric(26, 16),
	protein numeric(26, 16),
	calories numeric(26, 16),
	unit_type boolean,
	brand text,
	ingredient_id uuid,
	amount decimal,
	servings_name text,
	servings_amount decimal
);

CREATE TABLE user_meal_planner (
	id uuid PRIMARY KEY DEFAULT uuidv7(),
	name text NOT NULL,
	date date NOT NULL,
	category int REFERENCES food_categories (id) ON DELETE SET NULL,
	fats numeric(26, 16) NOT NULL,
	carbohydrates numeric(26, 16) NOT NULL,
	protein numeric(26, 16) NOT NULL,
	calories numeric(26, 16) NOT NULL,
	unit_type boolean NOT NULL, -- weight vs volume
	brand text,
	ingredient_id uuid REFERENCES ingredients (id) ON DELETE SET NULL,
	amount decimal NOT NULL, --total amount
	servings_name text NOT NULL,
	servings_amount decimal NOT NULL,
	user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	--household_id uuid REFERENCES households (id) ON DELETE SET NULL,
	--parent_id
	meal_plan_instance_id uuid,
	food_log_id uuid REFERENCES food_log (id) ON DELETE SET NULL
);

CREATE TABLE household_meal_planner (
	id uuid PRIMARY KEY DEFAULT uuidv7(),
	name text NOT NULL,
	date date NOT NULL,
	category int REFERENCES food_categories (id) ON DELETE SET NULL,
	fats numeric(26, 16) NOT NULL,
	carbohydrates numeric(26, 16) NOT NULL,
	protein numeric(26, 16) NOT NULL,
	calories numeric(26, 16) NOT NULL,
	unit_type boolean NOT NULL, -- weight vs volume
	brand text,
	ingredient_id uuid REFERENCES ingredients (id) ON DELETE SET NULL,
	amount decimal NOT NULL, --total amount
	servings_name text NOT NULL,
	servings_amount decimal NOT NULL,
	user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	household_id uuid REFERENCES households (id) ON DELETE SET NULL,
	--parent_id
	meal_plan_instance_id uuid
);

CREATE TABLE household_meal_planner_members (
	household_meal_planner_id uuid NOT NULL REFERENCES household_meal_planner (id) ON DELETE CASCADE,
	household_member_id uuid NOT NULL REFERENCES household_members (id) ON DELETE CASCADE,
	amount decimal NOT NULL,
	food_log_id uuid REFERENCES food_log (id) ON DELETE SET NULL,
	UNIQUE(household_meal_planner_id, household_member_id),
	UNIQUE(food_log_id)

);

CREATE VIEW meal_planner AS
	WITH items_with_members AS (
		SELECT DISTINCT id
		FROM household_meal_planner hm
		INNER JOIN household_meal_planner_members m ON ( m.household_meal_planner_id = hm.id )
	) 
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
		NULL AS household_id, 
		NULL AS household_amount,
		NULL AS household_member_id,
		'user' AS kind,
		meal_plan_instance_id,
		food_log_id
	FROM user_meal_planner
	UNION ALL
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
		m.amount,
		servings_name,
		servings_amount,
		user_id,
		household_id,
		hm.amount AS household_amount,
		m.household_member_id,
		'household' AS kind,
		meal_plan_instance_id,
		m.food_log_id
	FROM household_meal_planner hm
	LEFT JOIN household_meal_planner_members m ON ( m.household_meal_planner_id = hm.id )
	WHERE m.household_member_id IS NOT NULL OR hm.id NOT IN (SELECT id FROM items_with_members);

CREATE INDEX ON meal_plans ( user_id );
CREATE INDEX ON meal_plan_items ( meal_plan_id );
CREATE INDEX ON user_meal_planner ( user_id );
CREATE INDEX ON user_meal_planner ( date );
CREATE INDEX ON household_meal_planner ( user_id );
CREATE INDEX ON household_meal_planner ( date );

-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE create_update_meal_plan_items ( v_meal_plan_id uuid, v_items meal_plan_item[] ) AS $$
BEGIN
	MERGE INTO meal_plan_items mpi
		USING unnest(v_items) vi ON ( vi.id = mpi.id AND v_meal_plan_id = mpi.meal_plan_id )
		WHEN MATCHED THEN
			UPDATE 
				SET name = vi.name,
					day = vi.day,
					category = vi.category,
					fats = vi.fats,
					carbohydrates = vi.carbohydrates,
					protein = vi.protein,
					calories = vi.calories,
					unit_type = vi.unit_type,
					brand = vi.brand,
					ingredient_id = vi.ingredient_id,
					amount = vi.amount,
					servings_name = vi.servings_name,
					servings_amount = vi.servings_amount
		WHEN NOT MATCHED THEN
			INSERT ( name, day, category, fats, carbohydrates, protein, calories, unit_type, brand, ingredient_id, amount, servings_name, servings_amount, meal_plan_id ) VALUES ( 
				vi.name,
				vi.day,
				vi.category,
				vi.fats,
				vi.carbohydrates,
				vi.protein,
				vi.calories,
				vi.unit_type,
				vi.brand,
				vi.ingredient_id,
				vi.amount,
				vi.servings_name,
				vi.servings_amount,
				v_meal_plan_id
			);
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP VIEW IF EXISTS meal_planner;
DROP TABLE IF EXISTS user_meal_planner;
DROP TABLE IF EXISTS household_meal_planner_members;
DROP TABLE IF EXISTS household_meal_planner;
DROP TABLE IF EXISTS meal_plan_items;
DROP TABLE IF EXISTS meal_plans;
DROP PROCEDURE IF EXISTS create_update_meal_plan_items;
DROP TYPE IF EXISTS meal_plan_item;
