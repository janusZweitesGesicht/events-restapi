package routes

import (
	"log"
	"net/http"
	"strconv"

	"example.com/restapi/models"
	"github.com/gin-gonic/gin"
)


func getEvents(context *gin.Context) {
	events, err :=models.GetAllEvent()
	if err != nil {
		log.Printf("Failed to fetch events: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch events", "error": err.Error()})
		return
	}
	context.JSON(http.StatusOK, events)
}

func createEvent(context *gin.Context) {

	
	userId := context.GetInt64("userId")
	var event models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not pass request", "error": err.Error()})
		return
	}

	event.UserId = userId

	err = event.Save()
	if err != nil {
		log.Printf("Failed to fetch events: %v", err)
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not create event, try later", "error": err.Error()})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "event created", "event": event})
}

func getEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10,64)
	if err != nil {
   log.Printf("Failed to fetch events: %v", err)
   context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse event id", "error": err.Error()})
   return
	}
	event, err := models.GetEventById(eventId)
	if err!=nil {
		log.Printf("Failed to fetch event: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event", "error": err.Error()})
		return
	}
	context.JSON(http.StatusOK, event)
}

func updateEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10,64)
	if err != nil {
   log.Printf("Failed to fetch events: %v", err)
   context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse event id", "error": err.Error()})
   return
	}

	_, err = models.GetEventById(eventId)	
	if err!=nil {
		log.Printf("Failed to fetch event: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event", "error": err.Error()})
		return
	}
	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)
	if err != nil {
		log.Printf("Failed to parse: %v", err)
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not pass request", "error": err.Error()})
		return
	}
	updatedEvent.ID = eventId
	err = updatedEvent.Update()
		if err!=nil {
		log.Printf("Failed to update event: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update event", "error": err.Error()})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event has been updated"})
}

func deleteEvent (context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10,64)
	if err != nil {
		log.Printf("Failed to fetch events: %v", err)
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse event id", "error": err.Error()})
		return
	}

	event, err := models.GetEventById(eventId)	
	if err!=nil {
		log.Printf("Failed to fetch event: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event", "error": err.Error()})
		return
	}

	err = event.Delete()
	if err != nil {
		log.Printf("Failed to delete event: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not delete event", "error": err.Error()})
		
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event has been deleted"})
}