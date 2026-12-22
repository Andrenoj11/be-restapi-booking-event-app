package controllers

import (
	"be-restapi-booking-event-app/config"
	"be-restapi-booking-event-app/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateEvent(ctx *gin.Context) {
	var event models.Event
	err := ctx.ShouldBindJSON(&event)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	event.UserId = 1

	config.DB.Create(&event)
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Data berhasil dibuat",
		"event":   event,
	})

}

func GetEvents(ctx *gin.Context) {
	var events []models.Event

	config.DB.Find(&events)
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data tampil semua event",
		"event":   events,
	})
}

func GetEventById(ctx *gin.Context) {
	var event models.Event
	paramsId := ctx.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error
	if eventData != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Event tidak ditemukan",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data tampil detail event",
		"event":   event,
	})
}

func UpdateEvent(ctx *gin.Context) {
	var event models.Event
	paramsId := ctx.Param("id")

	if err := config.DB.First(&event, paramsId).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Event tidak ditemukan",
		})
		return
	}

	var input models.Event

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	config.DB.Model(&event).Updates(input)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil di update",
		"event":   event,
	})
}

func DeleteEvent(ctx *gin.Context) {
	var event models.Event
	paramsId := ctx.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error
	if eventData != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Event tidak ditemukan",
		})
		return
	}

	config.DB.Unscoped().Delete(&event)
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil di delete",
	})
}
