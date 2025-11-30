package handler

import (
	"errors"
	"net/http"
	"strings"
	todo "todo-app"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeader = "Authorization"
	userName            = "user"
)

func (h *Handler) userIdentity(c *gin.Context) {
	header := c.GetHeader(authorizationHeader)
	if header == "" {
		newErrorResponse(c, http.StatusUnauthorized, "empty auth header")
		return
	}

	headerParts := strings.Split(header, " ")
	if len(headerParts) != 2 {
		newErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return
	}

	user, err := h.services.Authorization.ParseToken(headerParts[1])

	if err != nil {
		newErrorResponse(c, http.StatusUnauthorized, err.Error())
	}

	c.Set(userName, user)
}

func getUserId(c *gin.Context) (int, error) {
	user, ok := c.Get(userName)
	if !ok {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, errors.New("Unauthorized")
	}

	userInfo, ok := user.(todo.User)
	if !ok {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, errors.New("Unauthorized")
	}

	return userInfo.Id, nil
}
