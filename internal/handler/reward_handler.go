package handler

import (
	"net/http"

	"stocky/internal/service"

	"github.com/gin-gonic/gin"
)

// RewardHandler holds service dependencies
type RewardHandler struct {
    RewardService *service.RewardService
}

// Constructor
func NewRewardHandler(rewardService *service.RewardService) *RewardHandler {
    return &RewardHandler{
        RewardService: rewardService,
    }
}

// CreateReward handles POST /reward
func (h *RewardHandler) CreateReward(c *gin.Context) {
    
    var req service.RewardRequest

    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Pass request to service layer
    rewardID,status ,err := h.RewardService.CreateRewardFromRequest(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "rewardId": rewardID,
        "status":   status,
    })
}
