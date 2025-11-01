package routes
import (
    "net/http"
    "github.com/gin-gonic/gin"
    "example/ingestionFlow/models"
    "example/ingestionFlow/utils"
)

func signup(context *gin.Context){
    var user models.User
    err := context.ShouldBindJSON( &user )
    if err != nil{
        context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse error"})
        return
    }
    err = user.Save()
    if err != nil{
        context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save user"})
        return
    }
    context.JSON(http.StatusCreated, gin.H{"message": "User created Succesfully"} )
}
func login(context *gin.Context){
    var user models.User
    err := context.ShouldBindJSON(&user)
    if err != nil{
        context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse email and password"})
        return
    }
    err = user.ValidateCredentials()
    if err != nil{
        context.JSON(http.StatusUnauthorized, gin.H{"message":"Could not authenticate user."})
        return
    }
    token, err :=  utils.GenerateToken(user.Email, user.ID)
    if err != nil{
        context.JSON(http.StatusInternalServerError, gin.H{"message":"Could not authenticate user."})
        return
    }
    context.JSON(http.StatusOK, gin.H{"message": "Login Succesfully", "token" : token} )
}