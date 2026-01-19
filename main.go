package main

import (
	v0 "services/controllers/v0"

	"github.com/gin-gonic/gin"
)

func main() {
	// Иницилизируем сервер
	r := gin.Default()

	// Регистрируем маршруты
	r.GET("/ping", v0.Ping)
	r.GET("/read", v0.ReadAllServices)
	r.GET("/read/:id", v0.ReadSpecializationByID)
	r.POST("/create", v0.CreateServiceHandler)
	r.PUT("/update/:id", v0.UpdateServicesHandler)
	r.DELETE("/delete/:id", v0.DeleteServiceHandler)

	// Запускаем сервер на порту 8082
	r.Run(":8082")
}
