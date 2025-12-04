package handler

import (
	"net/http"
	"stocky/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type PortfolioHandler struct {
	PortfolioService *service.PortfolioService
	Logger           *logrus.Logger
}

func NewPortfolioHandler(portfolioService *service.PortfolioService, logger *logrus.Logger) *PortfolioHandler {
	if logger == nil {
		logger = logrus.New()
	}

	return &PortfolioHandler{
		PortfolioService: portfolioService,
		Logger:           logger,
	}
}

// GET /today-stocks/:userId
func (h *PortfolioHandler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")

	data, err := h.PortfolioService.GetTodayStocks(c.Request.Context(), userID)
	if err != nil {
		h.Logger.WithError(err).Error("failed to fetch today's stocks")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

// GET /stats/:userId
func (h *PortfolioHandler) GetStats(c *gin.Context) {
	userID := c.Param("userId")

	data, err := h.PortfolioService.GetStats(c.Request.Context(), userID)
	if err != nil {
		h.Logger.WithError(err).Error("failed to fetch stats")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

//GET /historical-inr/:userId
func (h *PortfolioHandler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")

	data, err := h.PortfolioService.GetHistoricalINR(c.Request.Context(), userID)
	if err != nil {
		h.Logger.WithError(err).Error("failed to fetch historical INR")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}



// GET /portfolio/:userId
func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")

	data, err := h.PortfolioService.GetPortfolio(c.Request.Context(), userID)
	if err != nil {
		h.Logger.WithError(err).Error("failed to fetch portfolio")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}
