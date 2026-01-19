package v0

import (
	"net/http"
	"services/pkg/helpers"

	"github.com/gin-gonic/gin"
)

type CreateService struct {
	Name string `json:"name" binding:"required"`
}

func CreateServiceHandler(c *gin.Context) {
	// 1. Инициализируем структуру CreateService
	var service CreateService

	// 2. Проверяем, что JSON-данные корректны
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. Открываем соединение с базой данных
	db, err := helpers.Connect()
	if err != nil {
		panic(err)
	}
	defer helpers.Close(db)

	// 4. Создаем запись в базе данных
	var serviceId int64
	err = db.QueryRow("INSERT INTO services (name) VALUES ($1) RETURNING id;", service.Name).Scan(&serviceId)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 5. Возвращаем ID созданной специализации
	c.JSON(http.StatusCreated, gin.H{"id": serviceId})
}
