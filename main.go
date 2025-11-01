package main

import (
    "fmt"
    "example/ingestionFlow/db"
    "github.com/gin-gonic/gin"
    "example/ingestionFlow/routes"
)

func main (){
    //gin.SetMode(gin.ReleaseMode)
    db.InitDB()
    fmt.Println("Hello")
    server := gin.Default()
    routes.RegisterRoutes(server)
    server.Run(":8080")
}

