package api

import (
	"github.com/gin-gonic/gin"
	httpConfig "go-gin/internal/config/http"
	"go-gin/internal/service"
	"net/http"
	"strconv"
)

type UserApi struct {
	service.UserService
}

func NewUserApi() *UserApi {
	return &UserApi{}
}

func (u *UserApi) QueryUserById(c *gin.Context) {
	uid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, httpConfig.Response{
			Code: http.StatusBadRequest,
			Msg:  httpConfig.FailMsg,
			Data: "",
		})
	}
	user, err := u.GetById(int64(uid))
	if err != nil {
		c.JSON(http.StatusInternalServerError, httpConfig.Response{
			Code: http.StatusInternalServerError,
			Msg:  httpConfig.FailMsg,
			Data: "",
		})
		return
	}
	c.JSON(http.StatusOK, httpConfig.Response{
		Code: http.StatusOK,
		Msg:  httpConfig.SuccessMsg,
		Data: gin.H{"user": user},
	})
}
