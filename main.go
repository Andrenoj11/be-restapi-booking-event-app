package main

import (
	"be-restapi-booking-event-app/config"
	"be-restapi-booking-event-app/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	config.ConnectDB()
	server := gin.Default()

	// Route
	api := server.Group("/api")
	{
		api.GET("/events", getEvents)
		api.POST("/events", createEvent)

	}

	server.Run(":8080")
}

func getEvents(ctx *gin.Context) {
	events := models.GetAllEvents()

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success get events",
		"events":  events,
	})
}

func createEvent(ctx *gin.Context) {
	var event models.Event
	err := ctx.ShouldBindJSON(&event)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error":   err.Error(),
		})
		return
	}

	// Dummy
	tm := time.Now()
	event.DateTime = tm

	// save inputan
	event.Save()

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Create event",
		"event":   event,
	})
}
