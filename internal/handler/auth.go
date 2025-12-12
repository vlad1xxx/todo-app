package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vlad1xxx/todo-app/internal/domain"
)


func (h *Handler) signUp(c *gin.Context) {
	var input domain.User

	if err := c.BindJSON(&input); err != nil {
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	
}

func (h *Handler) signIn(c *gin.Context) {

}
