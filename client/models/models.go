package models

type RequestGenrator struct {
	Method   string `json:"method" binding:"required"`
	Url      string `json:"url" binding:"required"`
	Body     string `json:"body,omitempty" binding:"omitempty"`
	BodyType int    `json:"body_type" binding:"required"`
}

type Response struct {
	Code   int                 `json:"code"`
	Header map[string][]string `json:"header"`
	Body   string              `json:"body"`
}

type InternalResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

type EncryptedBase64Request struct {
	Payload string `json:"payload" binding:"required"`
}

type EncryptAESRequest struct {
	Payload   string `json:"payload" binding:"required"`
	SecretKey string `json:"secret_key" binding:"required"`
}
