package main

import (
	"context"
	//"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jmservic/feast/internal/database"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	platform := os.Getenv("PLATFORM")

	if platform != "test" {
		err := godotenv.Load()
		if err != nil {
			log.Fatalf("Error loading .env file: %s", err)
		}
		platform = os.Getenv("PLATFORM")
		if platform == "" {
			platform = "production"
		}
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("DB_URL must be set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	config, err := pgxpool.ParseConfig(dbUrl)
	if err != nil {
		log.Fatalf("Error parsing pool config: %s", err)
	}

	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		t, err := conn.LoadType(context.Background(), "serving_info") // serving_info type
		if err != nil {
			return err
		}
		conn.TypeMap().RegisterType(t)

		t, err = conn.LoadType(context.Background(), "_serving_info") // serving_info[] type
		if err != nil {
			return err
		}
		conn.TypeMap().RegisterType(t)

		t, err = conn.LoadType(context.Background(), "meal_plan_item") // meal_plan_item type
		if err != nil {
			return err
		}
		conn.TypeMap().RegisterType(t)

		t, err = conn.LoadType(context.Background(), "_meal_plan_item") // meal_plan_item[] type
		if err != nil {
			return err
		}

		conn.TypeMap().RegisterType(t)
		return nil
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatalf("Error opening the database: %s", err)
	}

	dbQueries := database.New(pool)

	cfg := apiConfig{
		db:       dbQueries,
		pool:     pool,
		platform: platform,
		secret:   jwtSecret,
	}

	handler := http.NewServeMux()

	/*handler.HandleFunc("/", func(w http.ResponseWriter, res *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello World! because of course..."))
	})*/
	// Authentication and Authorization
	handler.HandleFunc("POST /api/login", cfg.handlerLogin)
	handler.HandleFunc("POST /api/refresh", cfg.handlerRefresh)
	handler.HandleFunc("POST /api/revoke", cfg.handlerRevoke)

	// Users
	handler.HandleFunc("POST /api/users", cfg.handlerCreateUser)
	handler.Handle("PUT /api/users", cfg.middlewareAuthentication(cfg.handlerUpdateUser))
	handler.Handle("DELETE /api/users", cfg.middlewareAuthentication(cfg.handlerDeleteUser))

	// Households
	handler.Handle("POST /api/households", cfg.middlewareAuthentication(cfg.handlerCreateHousehold))
	handler.Handle("GET /api/households/{household_id}", cfg.middlewareAuthentication(cfg.handlerGetHousehold))
	handler.Handle("PUT /api/households/{household_id}", cfg.middlewareAuthentication(cfg.handlerUpdateHousehold))
	handler.Handle("DELETE /api/households/{household_id}", cfg.middlewareAuthentication(cfg.handlerDeleteHousehold))

	// Household Members
	//Might not need this one
	handler.Handle("GET /api/households/{household_id}/members", cfg.middlewareAuthentication(cfg.handlerGetHouseholdMembers))
	handler.Handle("POST /api/households/{household_id}/members", cfg.middlewareAuthentication(cfg.handlerCreateHouseholdMember))
	handler.Handle("GET /api/members/{member_id}", cfg.middlewareAuthentication(cfg.handlerGetHouseholdMember))
	handler.Handle("PUT /api/members/{member_id}", cfg.middlewareAuthentication(cfg.handlerUpdateHouseholdMember))
	handler.Handle("DELETE /api/members/{member_id}", cfg.middlewareAuthentication(cfg.handlerDeleteHouseholdMember))
	handler.Handle("GET /api/members/{member_id}/promote", cfg.middlewareAuthentication(cfg.handlerPromoteHouseholdMemberToHead))
	handler.Handle("GET /api/members/invites", cfg.middlewareAuthentication(cfg.handlerGetMemberInvites))
	handler.Handle("PUT /api/members/invites", cfg.middlewareAuthentication(cfg.handlerHandleMemberInvite))
	handler.Handle("POST /api/members/invites", cfg.middlewareAuthentication(cfg.handlerInviteUserToHousehold))
	handler.Handle("GET /api/members/leave", cfg.middlewareAuthentication(cfg.handlerLeaveHousehold))

	// Ingredients
	handler.Handle("GET /api/ingredients", cfg.middlewareAuthentication(cfg.handlerGetIngredients))
	handler.Handle("GET /api/ingredients/{ingredient_id}", cfg.middlewareAuthentication(cfg.handlerGetIngredient))
	handler.Handle("POST /api/ingredients", cfg.middlewareAuthentication(cfg.handlerCreateIngredient))
	handler.Handle("PATCH /api/ingredients/{ingredient_id}", cfg.middlewareAuthentication(cfg.handlerUpdateIngredient))
	handler.Handle("DELETE /api/ingredients/{ingredient_id}", cfg.middlewareAuthentication(cfg.handlerDeleteIngredient))

	// Food Log
	handler.Handle("GET /api/logs", cfg.middlewareAuthentication(cfg.handlerGetFoodItems))
	handler.Handle("GET /api/logs/{log_item_id}", cfg.middlewareAuthentication(cfg.handlerGetFoodItem))
	handler.Handle("POST /api/logs", cfg.middlewareAuthentication(cfg.handlerCreateFoodItem))
	handler.Handle("PATCH /api/logs/{log_item_id}", cfg.middlewareAuthentication(cfg.handlerUpdateFoodItem))
	handler.Handle("DELETE /api/logs/{log_item_id}", cfg.middlewareAuthentication(cfg.handlerDeleteFoodItem))

	// Meal Plans
	handler.Handle("GET /api/meal_plans", cfg.middlewareAuthentication(cfg.handlerGetMealPlans))
	handler.Handle("GET /api/meal_plans/{meal_plan_id}", cfg.middlewareAuthentication(cfg.handlerGetMealPlan))
	handler.Handle("POST /api/meal_plans", cfg.middlewareAuthentication(cfg.handlerCreateMealPlan))
	handler.Handle("PATCH /api/meal_plans/{meal_plan_id}", cfg.middlewareAuthentication(cfg.handlerUpdateMealPlan))
	handler.Handle("DELETE /api/meal_plans/{meal_plan_id}", cfg.middlewareAuthentication(cfg.handlerDeleteMealPlan))

	// Meal Planner
	handler.Handle("GET /api/meal_planners", cfg.middlewareAuthentication(cfg.handlerGetMealPlannerItems))
	handler.Handle("GET /api/meal_planners/{meal_planner_item_id}", cfg.middlewareAuthentication(cfg.handlerGetMealPlannerItem))
	handler.Handle("POST /api/meal_planners", cfg.middlewareAuthentication(cfg.handlerCreateUserMealPlannerItem))
	handler.Handle("PATCH /api/meal_planners/{meal_planner_item_id}", cfg.middlewareAuthentication(cfg.handlerUpdateUserMealPlannerItem))
	handler.Handle("DELETE /api/meal_planners/{meal_planner_item_id}", cfg.middlewareAuthentication(cfg.handlerDeleteUserMealPlannerItem))

	// Admin
	handler.HandleFunc("POST /admin/reset", cfg.handlerReset)
	/*handler.Handle("GET /authorized-endpoint", cfg.middlewareAuthentication(func(w http.ResponseWriter, res *http.Request, userId uuid.UUID) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello World! because of course..."))
	}))*/

	//Health
	handler.HandleFunc("GET /", func(w http.ResponseWriter, res *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("I'm healthy. Doing just fine"))
		if err != nil {
			log.Printf("Health Check error: %v", err)
		}
	})

	server := http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: time.Second * 16,
	}

	log.Printf("Serving on port: %v\n", port) // #nosec G706
	log.Fatalln(server.ListenAndServe())
}
