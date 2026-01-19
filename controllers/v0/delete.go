package v0

import (
	"net/http"
	"services/pkg/helpers"
	"strconv"

	"github.com/gin-gonic/gin"
)

func DeleteServiceHandler(c *gin.Context) {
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

	// 4. Удаляем специализацию из базы данных
	_, err = db.Exec("DELETE FROM services WHERE id = $1", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 5. Возвращаем статус 204 No Content
	c.Status(http.StatusNoContent)
}
