package main

import (
	"bank-service/internal/config"
	"bank-service/internal/database"
	"bank-service/internal/handler"
	"bank-service/internal/logger"
	"bank-service/internal/repository"
	"bank-service/internal/route"
	"bank-service/internal/scheduler"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	logger.Init("info")

	if err := godotenv.Load(); err != nil {
		logger.Log.Fatal("Error loading .env file")
	}

	loadedConfig := config.Load()

	logger.SetLevel(loadedConfig.LogLevel)

	pgpPublicKey, err := loadedConfig.LoadPGPPublicKey()
	if err != nil {
		logger.Log.WithError(err).Fatal("Error loading PGP public key")
	}
	pgpPrivateKey, err := loadedConfig.LoadPGPPrivateKey()
	if err != nil {
		logger.Log.WithError(err).Fatal("Error loading PGP private key")
	}

	db, err := database.Connect(loadedConfig.DBConnectionString())
	if err != nil {
		logger.Log.WithError(err).Fatal("Error connecting to database")
	}

	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	jwtManager := util.NewJWTManager(loadedConfig.JWTSecret)
	pgpManager := util.NewPGPManager(pgpPublicKey, pgpPrivateKey)
	hmacManager := util.NewHMACManager(loadedConfig.HMACSecret)

	userService := service.NewUserService(userRepo)
	emailService := service.NewEmailService(loadedConfig.SMTPConfig)
	notificationService := service.NewNotificationService(emailService, userService)

	accountRepo := repository.NewAccountRepository(db)
	accountService := service.NewAccountService(accountRepo, notificationService)
	accountHandler := handler.NewAccountHandler(accountService)

	cardRepo := repository.NewCardRepository(db)
	cardService := service.NewCardService(
		cardRepo,
		accountRepo,
		pgpManager,
		hmacManager,
		notificationService,
	)
	cardHandler := handler.NewCardHandler(cardService)

	transactionRepo := repository.NewTransactionRepository(db)
	transactionService := service.NewTransactionService(accountRepo, transactionRepo, db, notificationService)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	centralBankService := service.NewCentralBankService(loadedConfig.BankMargin)
	creditRepo := repository.NewCreditRepository(db)
	paymentScheduleRepo := repository.NewPaymentScheduleRepository(db)
	creditService := service.NewCreditService(creditRepo, paymentScheduleRepo, accountRepo, notificationService, centralBankService)
	creditHandler := handler.NewCreditHandler(creditService)

	authService := service.NewAuthService(userRepo, jwtManager, notificationService)
	authHandler := handler.NewAuthHandler(authService)

	analyticsService := service.NewAnalyticsService(transactionRepo, creditRepo, accountRepo, paymentScheduleRepo)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)

	adminHandler := handler.NewAdminHandler(userService, cardService)

	curScheduler := scheduler.NewScheduler(paymentScheduleRepo, creditRepo, accountRepo, transactionService, notificationService)
	curScheduler.Start()

	router := route.NewRouter(&route.RouterConfig{
		AuthHandler:        authHandler,
		AccountHandler:     accountHandler,
		CardHandler:        cardHandler,
		TransactionHandler: transactionHandler,
		CreditHandler:      creditHandler,
		AnalyticsHandler:   analyticsHandler,
		AdminHandler:       adminHandler,
		JwtManager:         jwtManager,
	})

	// Запуск сервера
	logger.Log.WithField("port", loadedConfig.ServerPort).Info("Server started")

	if err := http.ListenAndServe(":"+loadedConfig.ServerPort, router); err != nil {
		logger.Log.WithError(err).Fatal("Error starting server")
	}
}
