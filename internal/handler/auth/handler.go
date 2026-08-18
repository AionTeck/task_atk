package auth

import (
	"context"
	"net/http"
	"task_atk/internal/domain"

	"github.com/gin-gonic/gin"
)

type controller struct {
	ctx     context.Context
	service domain.AuthService
}

func NewController(ctx context.Context, rg *gin.RouterGroup, service domain.AuthService) {
	c := &controller{ctx: ctx, service: service}

	rg.POST("/auth/sign-up", c.SignUp)
	rg.POST("/auth/sign-in", c.SignIn)
}

// SignUp
// @Summary     Регистрация
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body body domain.RegisterDTO true "Данные регистрации"
// @Success     201 {object} map[string]string
// @Failure     400 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /auth/sign-up [post]
func (c *controller) SignUp(ginCtx *gin.Context) {
	var dto domain.RegisterDTO
	if err := ginCtx.Bind(&dto); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := c.service.Register(dto)
	if err != nil {
		ginCtx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ginCtx.JSON(http.StatusOK, gin.H{"token": token})
}

// SignIn
// @Summary     Логин
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body body domain.LoginDTO true "Данные логина"
// @Success     200 {object} map[string]string
// @Failure     401 {object} map[string]string
// @Router      /auth/sign-in [post]
func (c *controller) SignIn(ginCtx *gin.Context) {
	var dto domain.LoginDTO
	if err := ginCtx.Bind(&dto); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := c.service.Login(dto)
	if err != nil {
		ginCtx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ginCtx.JSON(http.StatusOK, gin.H{"token": token})
}
