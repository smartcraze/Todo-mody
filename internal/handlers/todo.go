package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/smartcraze/todo/internal/service"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(service *service.TodoService) *TodoHandler {
	return &TodoHandler{
		service: service,
	}
}

func (h *TodoHandler) GetTodos(c *gin.Context) {

	todos, err := h.service.GetAllTodos()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get todos",
		})
		return
	}

	c.JSON(http.StatusOK, todos)
}
