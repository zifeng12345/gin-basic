package wx

import (
	"encoding/json"
	"fmt"
	"net/http"
	"nwd/model/request"
	wxs "nwd/service/wx"
	"nwd/shared/log"
	"nwd/shared/response"

	"github.com/gin-gonic/gin"
)

func GetWxSigature(c *gin.Context) {
	var params request.WxSignatureReq
	err := json.NewDecoder(c.Request.Body).Decode(&params)
	if err != nil {
		log.GetLog().Error("", fmt.Sprintf("GetSigature, error:%v", err))
		response.Response(c.Writer, http.StatusInternalServerError, fmt.Sprintf("GetSigature, error:%v", err), "")
		return
	}

	data, err := wxs.GetWxService().GetSignature(params.Url, params.Type)
	if err != nil {
		log.GetLog().Error("", fmt.Sprintf("GetWxSigature failed, error:%v", err))
		response.Response(c.Writer, http.StatusInternalServerError, fmt.Sprintf("GetWxSigature, error:%v", err), "")
		return
	}

	log.GetLog().Info("", "get wx sigature success")
	response.Response(c.Writer, http.StatusOK, "GetWxSigature", data)
}

func GetWxToken(c *gin.Context) {
	data, err := wxs.GetWxService().GetToken()
	if err != nil {
		log.GetLog().Error("", fmt.Sprintf("GetWxToken failed, error:%v", err))
		response.Response(c.Writer, http.StatusInternalServerError, fmt.Sprintf("GetWxToken, error:%v", err), "")
		return
	}

	log.GetLog().Info("", "get wx token success")
	response.Response(c.Writer, http.StatusOK, "GetWxToken", data)
}

func GetWxTicket(c *gin.Context) {
	var params request.WxTokenReq
	err := json.NewDecoder(c.Request.Body).Decode(&params)
	if err != nil {
		log.GetLog().Error("", fmt.Sprintf("GetWxTicket, error:%v", err))
		response.Response(c.Writer, http.StatusInternalServerError, fmt.Sprintf("GetWxTicket, error:%v", err), "")
		return
	}

	data, err := wxs.GetWxService().GetTicket(params.Token, params.Type)
	if err != nil {
		log.GetLog().Error("", fmt.Sprintf("GetWxTicket failed, error:%v", err))
		response.Response(c.Writer, http.StatusInternalServerError, fmt.Sprintf("GetWxTicket, error:%v", err), "")
		return
	}

	log.GetLog().Info("", "get wx sigature success")
	response.Response(c.Writer, http.StatusOK, "GetWxTicket", data)
}
