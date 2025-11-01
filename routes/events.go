package routes

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "example/ingestionFlow/models"
)

func getEvents(context *gin.Context) {
    events, err := models.GetAllEvents()
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch data try again later"})
        return
    }
    context.JSON(http.StatusOK, events)
//     context.JSON(http.StatusOK, gin.H{"message": "Could not parse error"})

}
func getEvent(context *gin.Context) {
    eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not Parse event id"})
        return
    }
    event, err := models.GetEventById(eventId)
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event id"})
        return
    }
    context.JSON(http.StatusOK, event)
}

func createEvents(context *gin.Context){
    var event models.Event
    err := context.ShouldBindJSON( &event )
    if err != nil{
        context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse error"})
        return
    }
    userId := context.GetInt64("userId")
    event.UserID = userId
    err = event.Save()
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create table. Please try again later"})
        return
    }
    context.JSON(http.StatusCreated, gin.H{"message": "Event create Succesfully", "event" : event} )
}
func updateEvents(context *gin.Context) {
    eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not Parse event id"})
        return
    }
    event, err := models.GetEventById(eventId)
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event id"})
        return
    }
    userId := context.GetInt64("userId")
    if event.UserID != userId{
        context.JSON(http.StatusUnauthorized, gin.H{"message": "Not authorized to update event"})
        return
    }
    var updatedEvent models.Event
    err = context.ShouldBindJSON( &updatedEvent )
    if err != nil{
        context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse error"})
        return
    }
    updatedEvent.ID = eventId
    err = updatedEvent.Update()
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update event"})
        return
    }
    context.JSON(http.StatusCreated, gin.H{"message": "Event updated Succesfully"} )
}

func deleteEvent(context *gin.Context){
    eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not Parse event id"})
        return
    }
    event, err := models.GetEventById(eventId)
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event id"})
        return
    }
    userId := context.GetInt64("userId")
    if event.UserID != userId{
        context.JSON(http.StatusUnauthorized, gin.H{"message": "Not authorized to delete event"})
        return
    }
    err = event.Delete()
    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete event"})
        return
    }
    context.JSON(http.StatusCreated, gin.H{"message": "Event Deleted Succesfully"} )
}