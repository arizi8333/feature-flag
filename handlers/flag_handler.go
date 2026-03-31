package handlers

import (
	"fmt"
	"net/http"

	"github.com/alfarizi/feature-flag/database"
	"github.com/alfarizi/feature-flag/models"
	"github.com/gin-gonic/gin"
)

// CreateFlag handles POST /flags
func CreateFlag(c *gin.Context) {
	var flag models.Flag
	if err := c.ShouldBindJSON(&flag); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&flag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create flag"})
		return
	}

	c.JSON(http.StatusCreated, flag)
}

// GetFlags handles GET /flags
func GetFlags(c *gin.Context) {
	var flags []models.Flag
	database.DB.Find(&flags)
	c.JSON(http.StatusOK, flags)
}

// GetFlag handles GET /flags/:id
func GetFlag(c *gin.Context) {
	var flag models.Flag
	id := c.Param("id")

	if err := database.DB.First(&flag, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flag not found"})
		return
	}

	c.JSON(http.StatusOK, flag)
}

// UpdateFlag handles PUT /flags/:id
func UpdateFlag(c *gin.Context) {
	var flag models.Flag
	id := c.Param("id")

	if err := database.DB.First(&flag, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flag not found"})
		return
	}

	if err := c.ShouldBindJSON(&flag); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Save(&flag)
	database.RDB.Del(database.Ctx, fmt.Sprintf("flag:%s", flag.Key))
	c.JSON(http.StatusOK, flag)
}

// DeleteFlag handles DELETE /flags/:id
func DeleteFlag(c *gin.Context) {
	var flag models.Flag
	id := c.Param("id")

	if err := database.DB.First(&flag, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flag not found"})
		return
	}

	database.DB.Delete(&flag)
	database.RDB.Del(database.Ctx, fmt.Sprintf("flag:%s", flag.Key))
	c.JSON(http.StatusNoContent, nil)
}
