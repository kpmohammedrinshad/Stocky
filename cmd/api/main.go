package main

import (
	"os"

	httpadapter "stocky/internal/adapters/inbound/http"
	"stocky/internal/adapters/inbound/http/handler"
	"stocky/internal/adapters/outbound/feeprovider"
	"stocky/internal/adapters/outbound/postgres"
	"stocky/internal/adapters/outbound/priceprovider"
	"stocky/internal/application/usecase"
	"stocky/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	logger := logrus.New()
	logger.SetOutput(os.Stdout)
	logger.SetFormatter(&logrus.JSONFormatter{})

	gin.SetMode(gin.ReleaseMode)

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.WithError(err).Fatal("Failed to load application configuration")
	}

	db, err := postgres.NewConnection(cfg)
	if err != nil {
		logger.WithError(err).Fatal("Failed to connect to PostgreSQL")
	}
	defer db.Close()

	logger.Info("Connected to PostgreSQL")

	userRepository := postgres.NewUserRepository(db)
	rewardRepository := postgres.NewRewardRepository(db)
	ledgerRepository := postgres.NewLedgerRepository(db)
	stockPriceRepository := postgres.NewStockPriceRepository(db)

	priceProvider := priceprovider.NewMockProvider()
	feeProvider := feeprovider.NewMockProvider()

	createUserUseCase := usecase.NewCreateUserUseCase(userRepository)
	userHandler := handler.NewUserHandler(createUserUseCase)

	createRewardUseCase := usecase.NewCreateRewardUseCase(
		userRepository,
		rewardRepository,
		priceProvider,
		stockPriceRepository,
		feeProvider,
	)
	rewardHandler := handler.NewRewardHandler(createRewardUseCase)

	getTodayStocksUseCase := usecase.NewGetTodayStocksUseCase(rewardRepository, userRepository)
	todayStocksHandler := handler.NewTodayStocksHandler(getTodayStocksUseCase)

	getHistoricalINRUseCase := usecase.NewGetHistoricalINRUseCase(rewardRepository, userRepository)
	historicalINRHandler := handler.NewHistoricalINRHandler(getHistoricalINRUseCase)

	getStatsUseCase := usecase.NewGetStatsUseCase(rewardRepository, ledgerRepository, userRepository)
	statsHandler := handler.NewStatsHandler(getStatsUseCase)

	getPortfolioUseCase := usecase.NewGetPortfolioUseCase(ledgerRepository, userRepository)
	portfolioHandler := handler.NewPortfolioHandler(getPortfolioUseCase)

	router, err := httpadapter.NewRouter(
		userHandler,
		rewardHandler,
		todayStocksHandler,
		historicalINRHandler,
		statsHandler,
		portfolioHandler,
		logger,
	)
	if err != nil {
		logger.WithError(err).Fatal("Failed to initialize HTTP router")
	}

	logger.WithField("port", cfg.AppPort).Info("Starting Stocky HTTP server")

	if err := router.Run(":" + cfg.AppPort); err != nil {
		logger.WithError(err).Fatal("HTTP server stopped unexpectedly")
	}
}
