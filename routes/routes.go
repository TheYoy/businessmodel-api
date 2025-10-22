package routes

import (
    "github.com/gin-gonic/gin"
    "github.com/TheYoy/businessmodel-api/controllers"
)
   

func SetupRouter() *gin.Engine {
    r := gin.Default()

    api := r.Group("/api")
    {
        api.GET("/company", controllers.GetCompanys)
        api.POST("/company", controllers.CreateCompany)
    }

    return r
}