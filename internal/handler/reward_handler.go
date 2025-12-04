package handler

import (
	"fmt"
	"net/http"
	"stocky/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// RewardHandler holds service dependencies
type RewardHandler struct {
    RewardService *service.RewardService
    Logger          *logrus.Logger
}

// Constructor
func NewRewardHandler(rewardService *service.RewardService,  logger *logrus.Logger ) *RewardHandler {
    if logger == nil {
		logger = logrus.New()
	}
    return &RewardHandler{
        RewardService: rewardService,
        Logger:       logger,
    }
}

// CreateReward handles POST /reward
func (h *RewardHandler) CreateReward(c *gin.Context) {
    
    var req service.RewardRequest
    
    fmt.Printf("Incoming Reward Request: %+v\n", req)
    
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Check for duplicate request
    existingReward, err := h.RewardService.RewardRepo.GetByRequestID(c.Request.Context(), req.RequestID)

    fmt.Printf("Existing Reward Check: %+v, err: %v\n", existingReward, err)

    if err == nil && existingReward != nil {
        c.JSON(http.StatusOK, gin.H{
            "rewardId": existingReward.ID,
            "status":   existingReward.Status,
            "message":  "Duplicate request",
        })
        return
    }

    // Pass request to service layer
    rewardID, status, err := h.RewardService.CreateRewardFromRequest(
    c.Request.Context(),
    req,
)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "rewardId": rewardID,
        "status":   status,
    })
}
