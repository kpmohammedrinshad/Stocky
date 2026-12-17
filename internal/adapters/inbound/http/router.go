package http

import (
	"stocky/internal/adapters/inbound/http/handler"
	"stocky/internal/adapters/inbound/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func NewRouter(
	userHandler *handler.UserHandler,
	rewardHandler *handler.RewardHandler,
	todayStocksHandler *handler.TodayStocksHandler,
	historicalINRHandler *handler.HistoricalINRHandler,
	statsHandler *handler.StatsHandler,
	portfolioHandler *handler.PortfolioHandler,
	logger *logrus.Logger,
) (*gin.Engine, error) {

	router := gin.New()

	router.HandleMethodNotAllowed = true

	router.Use(gin.Recovery())
	router.Use(middleware.LogrusLogger(logger))

	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	api := router.Group("/api/v1")
	{
		api.POST("/users", userHandler.CreateUser)
		api.POST("/reward", rewardHandler.CreateReward)
		api.GET("/today-stocks/:userId", todayStocksHandler.GetTodayStocks)
		api.GET("/historical-inr/:userId", historicalINRHandler.GetHistoricalINR)
		api.GET("/stats/:userId", statsHandler.GetStats)
		api.GET("/portfolio/:userId", portfolioHandler.GetPortfolio)
	}

	return router, nil
}
