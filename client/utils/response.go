package utils

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/Dailiduzhou/hacker_GUI_game/client/models"
)

type TextInfo struct {
	Text      string `json:"text"`       // 服务端在这里返回每个检查点的提示
	ExtraInfo string `json:"extra_info"` // 服务端在这里返回额外，这里放图片 []byte
}

type Response struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Data    TextInfo `json:"data"`
}

type HttpResponse struct {
	Body Response `json:"body"`
	Raw  string
	raw  *http.Response
}

// ShowBody ... 输出 response body
// TODO: 美化输出
func (r *HttpResponse) ShowBody() {
	if len(r.Raw) != 0 {
		fmt.Println("Body:")
		fmt.Println(r.Raw)
		return
	}

	fmt.Println("Message:")
	fmt.Println("response body:")
	fmt.Println("1.Message:")
	fmt.Println(r.Body.Message)
	fmt.Println("2.Text:")
	fmt.Println(r.Body.Data.Text)
	fmt.Println("3.ExtraInfo:")
	fmt.Println(r.Body.Data.ExtraInfo)
}

// ShowHeader ... 输出 response header
func (r *HttpResponse) ShowHeader() {
	fmt.Println("response header:")
	for key, value := range r.raw.Header {
		if key != "code" {
			for _, v := range value {
				fmt.Println(key + " : " + v)
			}
		}
	}
}

// FormatRespHeader ... 返回原格式的 resposne header
func (r *HttpResponse) FormatRespHeader() map[string][]string {
	headers := make(map[string][]string)

	for key, values := range r.raw.Header {
		if strings.ToLower(key) == "code" {
			continue
		}

		headers[key] = values
	}

	return headers
}

// FormatRespBody ... 返回优化过的 response body
func (r *HttpResponse) FormatRespBody() string {
	body := ""
	if len(r.Raw) != 0 {
		body += fmt.Sprintf("Body:\n%s", r.Raw)
		return body
	}

	body += fmt.Sprintf("Message:\nresponse body:\n1.Message:\n%s\n2.Text:\n%s\n3.ExtraInfo:\n%s",
		r.Body.Message,
		r.Body.Data.Text,
		r.Body.Data.ExtraInfo)
	return body
}

func (r *HttpResponse) FormatResp(code int) models.Response {
	header := r.FormatRespHeader()
	body := r.FormatRespBody()

	return models.Response{
		Code:   code,
		Header: header,
		Body:   body,
	}
}

// GetHeader ... 获取请求头
func (r *HttpResponse) GetHeader(key string) ([]string, error) {
	if key == "" {
		return nil, errors.New("GetHeader Err : key is invalid")
	}
	return r.raw.Header.Values(key), nil
}

// DownloadFile ... 下载文件
func (r *HttpResponse) Save(path string) (err error) {
	if path == "" {
		return errors.New("path is invalid")
	}

	imageBytes, err := base64.StdEncoding.DecodeString(r.Body.Data.ExtraInfo)
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(path, imageBytes, 0777)
	if err != nil {
		return err
	}

	// fmt.Println(fmt.Sprintf("download file successed at %s", path))

	return nil
}

func resolveResponse(response *HttpResponse) (err error) {
	body, err := ioutil.ReadAll(response.raw.Body)

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			panic("GetResponse close body failed")
		}
	}(response.raw.Body)

	if err != nil {
		return
	}

	if strings.Contains(response.raw.Header.Get("Content-Type"), "application/json") {
		err = json.Unmarshal(body, &response.Body)
		if err != nil {
			return
		}
	} else {
		response.Raw = string(body)
	}

	return
}
