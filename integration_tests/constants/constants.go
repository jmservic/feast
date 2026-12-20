package constants

const (
	FoodLogsPath                = "/api/logs"
	FoodlogsIdPath              = FoodLogsPath + "/%v"
	HouseholdsPath              = "/api/households"
	IngredientsPath             = "/api/ingredients"
	IngredientsIdPath           = IngredientsPath + "/%v"
	UsersPath                   = "/api/users"
	LeaveHouseholdPath          = HouseholdMembersPath + "/leave"
	LoginPath                   = "/api/login"
	MealPlansPath               = "/api/meal_plans"
	MealPlansIdPath             = MealPlansPath + "/%v"
	MealPlannersPath            = "/api/meal_planners"
	MealPlannersIdPath          = MealPlannersPath + "/%v"
	RefreshPath                 = "/api/refresh"
	HouseholdMembersPath        = "/api/members"
	HouseholdIdMembersPath      = HouseholdsPath + "/%v/members"
	HouseholdMembersPromotePath = HouseholdMembersPath + "/%v/promote"
	InvitesPath                 = HouseholdMembersPath + "/invites"
)
