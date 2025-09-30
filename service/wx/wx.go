package wx

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"nwd/config"
	"nwd/model/response"
	"time"
)

type WxService struct{}

func GetWxService() *WxService {
	return &WxService{}
}

//https://qyapi.weixin.qq.com/cgi-bin/ticket/get?access_token=ACCESS_TOKEN&type=agent_config

const (
	GetTokenUrl            = "http://59.46.46.75:81/cgi-bin/gettoken"
	GetTicketUrl           = "http://59.46.46.75:81/cgi-bin/get_jsapi_ticket"
	GetEnterpriseTicketUrl = "http://59.46.46.75:81/cgi-bin/ticket/get"
	Noncestr               = "dashoohuachuang"
)

func (w *WxService) GetSignature(url, ticketType string) (*response.WxSignatureResp, error) {
	var data response.WxSignatureResp
	token, err := w.GetToken()
	if err != nil {
		return nil, err
	}

	fmt.Println("token:", token)

	ticket, err := w.GetTicket(token, ticketType)
	if err != nil {
		return nil, err
	}

	fmt.Println("ticket:", ticket)
	timeStamp := time.Now().Unix()
	string1 := ""
	if url != "" {
		string1 = fmt.Sprintf("jsapi_ticket=%s&noncestr=%s&timestamp=%d&url=%s", ticket, Noncestr, timeStamp, url)
	} else {
		string1 = fmt.Sprintf("jsapi_ticket=%s&timestamp=%d", ticket, timeStamp)
	}

	fmt.Println("string1:", string1)
	signature := getSigature(string1)

	data.Signature = signature
	data.Noncestr = Noncestr
	data.Timestamp = timeStamp
	data.Url = url
	data.Ticket = ticket

	return &data, nil
}

func (w *WxService) GetToken() (string, error) {
	fmt.Println("getToken")

	wxConf := config.GetConfig().GetWxConf()
	fmt.Println("wxConf:", wxConf)

	api := fmt.Sprintf("%s?corpid=%s&corpsecret=%s", GetTokenUrl, url.QueryEscape(wxConf.Corpid), url.QueryEscape(wxConf.Secret))

	fmt.Println("api:", api)

	resp, err := http.Get(api)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var tokenRes response.WxTokenResp
	if err := json.Unmarshal(body, &tokenRes); err != nil {
		return "", err
	}

	fmt.Println("tokenRes:", tokenRes)

	return tokenRes.AccessToken, nil
}

func (w *WxService) GetTicket(token, ticketType string) (string, error) {
	fmt.Println("getTicket")
	fmt.Println("token:", token, " ticketType:", ticketType)

	/*
		api := ""
		if ticketType == "config" || ticketType == "" {
			api = fmt.Sprintf("%s?access_token=%s", GetTicketUrl, url.QueryEscape(token))
		} else {
			api = fmt.Sprintf("%s?access_token=%s&type=agent_config", GetEnterpriseTicketUrl, url.QueryEscape(token))
		}
	*/

	api := fmt.Sprintf("%s?access_token=%s", GetTicketUrl, url.QueryEscape(token))

	fmt.Println("GetTicket - api:", api)

	resp, err := http.Get(api)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var ticketRes response.WxTicketResp
	if err := json.Unmarshal(body, &ticketRes); err != nil {
		return "", err
	}

	return ticketRes.Ticket, nil
}

func getSigature(data string) string {
	h := sha1.New()
	h.Write([]byte(data))

	// 获取 SHA1 二进制摘要
	hashBytes := h.Sum(nil)

	// 转成十六进制字符串
	signature := hex.EncodeToString(hashBytes)

	return signature
}
