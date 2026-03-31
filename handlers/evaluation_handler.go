package handlers

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"strings"

	"github.com/alfarizi/feature-flag/database"
	"github.com/alfarizi/feature-flag/logger"
	"github.com/alfarizi/feature-flag/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type EvaluationRequest struct {
	UserID     string                 `json:"user_id"`
	Attributes map[string]interface{} `json:"attributes"`
}

type EvaluationResponse struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}

// EvaluateFlag handles POST /evaluate/:key
func EvaluateFlag(c *gin.Context) {
	key := c.Param("key")
	var req EvaluationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var flag models.Flag
	// 0. Cache check
	cacheKey := fmt.Sprintf("flag:%s", key)
	val, err := database.RDB.Get(database.Ctx, cacheKey).Result()
	if err == nil {
		json.Unmarshal([]byte(val), &flag)
	} else {
		if err := database.DB.Where("key = ? AND enabled = ?", key, true).First(&flag).Error; err != nil {
			c.JSON(http.StatusOK, EvaluationResponse{Enabled: false, Reason: "Flag not found or disabled"})
			return
		}
		// Set cache
		data, _ := json.Marshal(flag)
		database.RDB.Set(database.Ctx, cacheKey, data, 0)
	}

	// 1. Rule-based targeting (Simple implementation for demo)
	// Example rule: {"rules": [{"attribute": "email", "operator": "ends_with", "value": "@example.com"}]}
	if flag.Rules != "" {
		var rules map[string]interface{}
		if err := json.Unmarshal([]byte(flag.Rules), &rules); err == nil {
			if r, ok := rules["rules"].([]interface{}); ok {
				for _, item := range r {
					rule := item.(map[string]interface{})
					attr := rule["attribute"].(string)
					op := rule["operator"].(string)
					val := rule["value"].(string)

					if reqAttr, ok := req.Attributes[attr].(string); ok {
						if op == "ends_with" && strings.HasSuffix(reqAttr, val) {
							c.JSON(http.StatusOK, EvaluationResponse{Enabled: true, Reason: "Matched rule"})
							return
						}
						if op == "equals" && reqAttr == val {
							c.JSON(http.StatusOK, EvaluationResponse{Enabled: true, Reason: "Matched rule"})
							return
						}
					}
				}
			}
		}
	}

	// 2. Percentage Rollout
	if flag.RolloutPercentage > 0 {
		hash := fnv.New32a()
		hash.Write([]byte(req.UserID + key))
		score := hash.Sum32() % 100

		if int(score) < flag.RolloutPercentage {
			c.JSON(http.StatusOK, EvaluationResponse{Enabled: true, Reason: fmt.Sprintf("Rollout score %d < %d", score, flag.RolloutPercentage)})
			return
		}
		c.JSON(http.StatusOK, EvaluationResponse{Enabled: false, Reason: fmt.Sprintf("Rollout score %d >= %d", score, flag.RolloutPercentage)})
		return
	}

	// Metrics & Logging
	database.RDB.Incr(database.Ctx, fmt.Sprintf("metrics:eval:%s", key))
	logger.Log.Info("Flag evaluated",
		zap.String("key", key),
		zap.String("user_id", req.UserID),
		zap.Bool("enabled", true),
		zap.String("reason", "Flag enabled globally"),
	)
	c.JSON(http.StatusOK, EvaluationResponse{Enabled: true, Reason: "Flag enabled globally"})
}
