package routes

import (
	"database/sql"

	"budget-api/api/budget"
	"budget-api/api/forms"
	"budget-api/api/config"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(engine *gin.Engine, db *sql.DB, cfg *config.Config) {
	// Budget API routes
	budgetSvc := budget.NewService(cfg.PricingConfig)
	budgetRepo := budget.NewRepository(db)
	budgetHandler := budget.NewHandler(budgetSvc, budgetRepo)

	budgetGroup := engine.Group("/api/budget")
	{
		budgetGroup.POST("/estimate", budgetHandler.Estimate)
		budgetGroup.POST("/save", budgetHandler.SaveEstimation)
	}

	// Forms API routes
	formsRepo := forms.NewRepository(db)
	formsSvc := forms.NewService(formsRepo, budgetSvc, cfg.FormsConfig, cfg.PricingConfig)
	formsHandler := forms.NewHandler(formsSvc)

	formsGroup := engine.Group("/api/forms")
	{
		formsGroup.POST("/submissions", formsHandler.CreateSubmission)
		formsGroup.GET("/submissions/:id", formsHandler.GetSubmission)
		formsGroup.GET("/submissions", formsHandler.ListSubmissions)
		formsGroup.PUT("/submissions/:id/budget", formsHandler.UpdateBudget)
	}
}
