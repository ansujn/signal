package api

import (
	"context"
	"fmt"
	"net/http"

	"antistra/api/handlers"
	"antistra/pkg/logger"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

type Server struct {
	router *echo.Echo
	port   int
}

func NewServer(port int, stratHandler *handlers.StrategyHandler, alertHandler *handlers.AlertHandler, marketHandler *handlers.MarketHandler, backtestHandler *handlers.BacktestHandler) *Server {
	e := echo.New()

	// ... Middleware ...
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:    true,
		LogStatus: true,
		LogMethod: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			logger.Log.Info("request",
				zap.String("URI", v.URI),
				zap.Int("status", v.Status),
				zap.String("method", v.Method),
			)
			return nil
		},
	}))

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
	}))

	// Register Routes
	stratHandler.RegisterRoutes(e)
	e.GET("/alerts", alertHandler.ListAlerts)
	e.GET("/market/bars", marketHandler.GetBars)
	e.GET("/market/symbols", marketHandler.GetSymbols)

	// Backtest
	e.POST("/strategies/:id/backtest", backtestHandler.RunBacktest)

	return &Server{
		router: e,
		port:   port,
	}
}

func (s *Server) Start() error {
	logger.Log.Info("Starting server", zap.Int("port", s.port))
	return s.router.Start(fmt.Sprintf(":%d", s.port))
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.router.Shutdown(ctx)
}
