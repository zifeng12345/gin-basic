package request

type WxSignatureReq struct {
	Url  string `json:"url"`
	Type string `json:"type"` //1: jsapi 2: agent_config
}

type WxTokenReq struct {
	Token string `json:"token"`
	Type  string `json:"type"` //1: jsapi 2: agent_config
}
