package v0

import (
	"net/http"
	"services/pkg/helpers"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Services struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func ReadAllServices(c *gin.Context) {
	// 1. Подключаемся к базе данных
	db, err := helpers.Connect()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer db.Close()

	// 2. Получаем все специализации из базы данных
	var services []Services
	servicesRows, err := db.Query("SELECT * FROM services;")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer servicesRows.Close()

	// 3. Сканируем результаты запроса и заполняем структуру Specialization
	for servicesRows.Next() {
		var service Services
		err := servicesRows.Scan(&service.ID, &service.Name, &service.CreatedAt, &service.UpdatedAt)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		services = append(services, service)
	}

	// 4. Возвращаем специализации в формате JSON
	c.JSON(http.StatusOK, services)
}

func ReadSpecializationByID(c *gin.Context) {
	// 1. Получаем ID специализации из URL
	idStr := c.Param("id")

	// 2. Преобразуем ID в число, иначе возвращаем ошибку
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	// 3. Открываем соединение с базой данных
	db, err := helpers.Connect()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer helpers.Close(db)

	// 4. Получаем специализацию по ID из базы данных
	serv, err := db.Query("SELECT * FROM services WHERE id = $1;", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer serv.Close()

	var service Services
	if serv.Next() {
		err := serv.Scan(&service.ID, &service.Name, &service.CreatedAt, &service.UpdatedAt)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	}

	// 5. Возвращаем специализацию в формате JSON
	c.JSON(http.StatusOK, service)
}
