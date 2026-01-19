package v0

import (
	"net/http"
	"services/pkg/helpers"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UpdateServices struct {
	Name string `json:"name" binding:"required"`
}

func UpdateServicesHandler(c *gin.Context) {
	// 1. Получаем ID специализации из параметров запроса
	idStr := c.Param("id")

	// 2. Преобразуем ID в целое число
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	// 3. Получаем данные специализации из тела запроса
	var spec UpdateServices
	if err := c.ShouldBindJSON(&spec); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 3. Открываем соединение с базой данных
	db, err := helpers.Connect()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer helpers.Close(db)

	// 4. Обновляем специализацию в базе данных
	_, err = db.Exec("UPDATE services SET name = $1 WHERE id = $2", spec.Name, id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 5. Возвращаем статус 204 No Content
	c.JSON(200, gin.H{"id": id})
}
