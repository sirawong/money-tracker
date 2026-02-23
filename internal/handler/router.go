package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/siraphopw/money-tracker/internal/handler/handler"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/pkg/token"
)

func ProvideRouter(
	tokenMaker *token.PasetoMaker,
	authHandler *handler.AuthHandler,
	bookHandler *handler.BookHandler,
	categoryHandler *handler.CategoryHandler,
	accountHandler *handler.AccountHandler,
	transactionHandler *handler.TransactionHandler,
	installmentHandler *handler.InstallmentHandler,
	budgetHandler *handler.BudgetHandler,
	savingGoalHandler *handler.SavingGoalHandler,
	analyticsHandler *handler.AnalyticsHandler,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.GinSlog())

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		authRoutes := v1.Group("/auth")
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)

		protected := v1.Group("/")
		protected.Use(middleware.Auth(tokenMaker))

		books := protected.Group("/books")
		books.POST("", bookHandler.Create)
		books.GET("", bookHandler.List)
		books.GET("/:book_id", bookHandler.Get)
		books.PUT("/:book_id", bookHandler.Update)
		books.DELETE("/:book_id", bookHandler.Delete)

		categories := protected.Group("/books/:book_id/categories")
		categories.POST("", categoryHandler.Create)
		categories.GET("", categoryHandler.List)
		categories.GET("/:category_id", categoryHandler.Get)
		categories.PUT("/:category_id", categoryHandler.Update)
		categories.DELETE("/:category_id", categoryHandler.Delete)

		accounts := protected.Group("/books/:book_id/accounts")
		accounts.POST("", accountHandler.Create)
		accounts.GET("", accountHandler.List)
		accounts.GET("/:account_id", accountHandler.Get)
		accounts.PUT("/:account_id", accountHandler.Update)
		accounts.DELETE("/:account_id", accountHandler.Delete)

		txs := protected.Group("/books/:book_id/transactions")
		txs.POST("", transactionHandler.Create)
		txs.GET("", transactionHandler.List)
		txs.GET("/:transaction_id", transactionHandler.Get)

		installs := protected.Group("/books/:book_id/installments")
		installs.POST("", installmentHandler.Create)
		installs.GET("", installmentHandler.List)
		installs.GET("/:installment_id", installmentHandler.Get)
		installs.POST("/:installment_id/pay", installmentHandler.Pay)
		installs.DELETE("/:installment_id", installmentHandler.Cancel)

		budgets := protected.Group("/books/:book_id/budgets")
		budgets.POST("", budgetHandler.Create)
		budgets.GET("", budgetHandler.List)
		budgets.GET("/:budget_id", budgetHandler.Get)
		budgets.PUT("/:budget_id", budgetHandler.Update)
		budgets.DELETE("/:budget_id", budgetHandler.Delete)
		budgets.POST("/:budget_id/categories", budgetHandler.AddCategory)
		budgets.DELETE("/:budget_id/categories/:category_id", budgetHandler.RemoveCategory)

		goals := protected.Group("/books/:book_id/saving-goals")
		goals.POST("", savingGoalHandler.Create)
		goals.GET("", savingGoalHandler.List)
		goals.GET("/:goal_id", savingGoalHandler.Get)
		goals.PUT("/:goal_id", savingGoalHandler.Update)
		goals.DELETE("/:goal_id", savingGoalHandler.Delete)
		goals.POST("/:goal_id/deposit", savingGoalHandler.Deposit)
		goals.POST("/:goal_id/withdraw", savingGoalHandler.Withdraw)

		analytics := protected.Group("/books/:book_id/analytics")
		analytics.GET("/cash-flow", analyticsHandler.CashFlow)
		analytics.GET("/spending-breakdown", analyticsHandler.SpendingBreakdown)
		analytics.GET("/net-worth", analyticsHandler.NetWorth)
		analytics.GET("/credit-cards", analyticsHandler.CreditCards)
		analytics.GET("/saving-goals", analyticsHandler.SavingGoalVelocity)
		analytics.GET("/claim-exposure", analyticsHandler.ClaimExposure)
	}

	return r
}
