package routes

import (
    "strconv"
    "net/http"
    "github.com/gin-gonic/gin"
    "example/ingestionFlow/models"
)
func registerForEvent(context *gin.Context){
    userId := context.GetInt64("userId")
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
    err = event.Register(userId)
    if err != nil{
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not register"})
        return
    }
    context.JSON(http.StatusCreated, gin.H{"message": "Registered Succesfully"} )
}

func cancelRegistration(context *gin.Context){
    userId := context.GetInt64("userId")
    eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
    var event models.Event
    event.ID = eventId
    err = event.CancelRegistration(userId)
    if err != nil{
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not cancel register"})
        return
    }
    context.JSON(http.StatusCreated, gin.H{"message": "Registered cancel Succesfully"} )
}
