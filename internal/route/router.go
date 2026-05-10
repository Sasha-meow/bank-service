package route

import (
	"bank-service/internal/handler"
	"bank-service/internal/middleware"
	"bank-service/internal/util"
	"net/http"

	"github.com/gorilla/mux"
)

type RouterConfig struct {
	AuthHandler        *handler.AuthHandler
	AccountHandler     *handler.AccountHandler
	CardHandler        *handler.CardHandler
	TransactionHandler *handler.TransactionHandler
	CreditHandler      *handler.CreditHandler
	AnalyticsHandler   *handler.AnalyticsHandler
	AdminHandler       *handler.AdminHandler
	JwtManager         *util.JWTManager
}

func NewRouter(config *RouterConfig) *mux.Router {
	router := mux.NewRouter()

	router.Use(middleware.LoggingMiddleware)

	router.HandleFunc("/register", config.AuthHandler.Register).Methods("POST")
	router.HandleFunc("/login", config.AuthHandler.Login).Methods("POST")

	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(config.JwtManager))

	protected.HandleFunc("/accounts", config.AccountHandler.CreateAccount).Methods("POST")
	protected.HandleFunc("/accounts", config.AccountHandler.GetAccounts).Methods("GET")
	protected.HandleFunc("/accounts/{id}", config.AccountHandler.GetAccount).Methods("GET")

	protected.HandleFunc("/cards", config.CardHandler.CreateCard).Methods("POST")
	protected.HandleFunc("/cards", config.CardHandler.GetCards).Methods("GET")
	protected.HandleFunc("/cards/{id}", config.CardHandler.GetCard).Methods("GET")

	protected.HandleFunc("/transfers", config.TransactionHandler.Transfer).Methods("POST")
	protected.HandleFunc("/accounts/{id}/deposit", config.TransactionHandler.Deposit).Methods("PUT")
	protected.HandleFunc("/accounts/{id}/withdraw", config.TransactionHandler.Withdraw).Methods("PUT")
	protected.HandleFunc("/accounts/{id}/transactions", config.TransactionHandler.GetTransactionHistory).Methods("GET")

	protected.HandleFunc("/credits", config.CreditHandler.CreateCredit).Methods("POST")
	protected.HandleFunc("/credits", config.CreditHandler.GetCredits).Methods("GET")
	protected.HandleFunc("/credits/{id}/schedule", config.CreditHandler.GetCreditSchedule).Methods("GET")

	protected.HandleFunc("/analytics/expenses", config.AnalyticsHandler.GetExpenses).Methods("GET")
	protected.HandleFunc("/analytics/income", config.AnalyticsHandler.GetIncome).Methods("GET")
	protected.HandleFunc("/analytics/credit-load", config.AnalyticsHandler.GetCreditLoad).Methods("GET")
	protected.HandleFunc("/accounts/{id}/forecast", config.AnalyticsHandler.GetForecast).Methods("GET")

	admin := router.PathPrefix("/admin").Subrouter()
	admin.Use(middleware.AuthMiddleware(config.JwtManager))

	admin.HandleFunc("/users", middleware.AdminMiddleware(config.AdminHandler.GetAllUsers)).Methods("GET")
	admin.HandleFunc("/users/{id}", middleware.AdminMiddleware(config.AdminHandler.GetUserById)).Methods("GET")
	admin.HandleFunc("/cards/{id}/block", middleware.AdminMiddleware(config.AdminHandler.BlockCard)).Methods("PUT")
	admin.HandleFunc("/cards/{id}/unblock", middleware.AdminMiddleware(config.AdminHandler.UnblockCard)).Methods("PUT")

	router.HandleFunc("/health", func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte("ok"))
	}).Methods("GET")

	return router
}
