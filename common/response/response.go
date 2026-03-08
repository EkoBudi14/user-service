package response

import (
	"net/http"
	"user-service/constants"
	errConstant "user-service/constants/error"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status  string      `json:"status"`
	Message any         `json:"message"`
	Data    interface{} `json:"data"`
	Token   *string     `json:"token,omitempty"`
}

type ParamHTTPResp struct {
	Code    int
	Err     error
	Message *string
	Gin     *gin.Context
	Data    interface{}
	Token   *string
}

func HttpResponse(params ParamHTTPResp) {
	if params.Err == nil {
		params.Gin.JSON(params.Code, Response{
			Status:  constants.Success,
			Message: http.StatusText(http.StatusOK),
			Data:    params.Data,
			Token:   params.Token,
		})
		return
	}

	message := errConstant.ErrInternalServerError.Error()
	if params.Message != nil {
		message = *params.Message
	} else if params.Err != nil {
		if errConstant.ErrMapping(params.Err) {
			message = params.Err.Error()
		}
	}

	params.Gin.JSON(params.Code, Response{
		Status:  constants.Error,
		Message: message,
		Data:    params.Data,
	})

	return
}
