package main

import (
    "log"
    "github.com/TheYoy/businessmodel-api/config"
    "github.com/TheYoy/businessmodel-api/routes"
    "github.com/joho/godotenv"
	_ "github.com/TheYoy/businessmodel-api/docs" // เปลี่ยนเป็น path ของโปรเจคคุณ
	swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
    _ = godotenv.Load()

    if err := config.ConnectDB(); err != nil {
        log.Fatalf("DB connection failed: %v", err)
    }
	
    r := routes.SetupRouter()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    r.Run(":8080")
}