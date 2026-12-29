package util

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

/*
	Cloudflare Turnstile 人机校验
	前台上报组件生成的令牌, 服务端用私有密钥向官方接口确认令牌是否有效
*/

// turnstileVerifyURL 单独定义成变量, 测试时指向本地服务
var turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var turnstileHTTPClient = &http.Client{Timeout: 8 * time.Second}

// turnstileResponse siteverify 响应结构, error-codes 只用于服务端排查
type turnstileResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

// VerifyTurnstile 校验 Turnstile 令牌, remoteIP 可为空, 仅用于官方接口的风险判断
func VerifyTurnstile(secret, token, remoteIP string) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("Chưa cấu hình xác minh người dùng khi đăng ký, tạm thời không thể đăng ký")
	}
	if strings.TrimSpace(token) == "" {
		return errors.New("Vui lòng hoàn thành xác minh người dùng trước")
	}
	form := url.Values{"secret": {secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	resp, err := turnstileHTTPClient.PostForm(turnstileVerifyURL, form)
	if err != nil {
		log.Println("Yêu cầu xác minh Turnstile thất bại: ", err)
		return errors.New("Dịch vụ xác minh người dùng tạm thời không khả dụng, vui lòng thử lại sau")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Println("Xác minh Turnstile trả về trạng thái bất thường: ", resp.StatusCode)
		return errors.New("Dịch vụ xác minh người dùng tạm thời không khả dụng, vui lòng thử lại sau")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		log.Println("Đọc kết quả xác minh Turnstile thất bại: ", err)
		return errors.New("Xác minh người dùng thất bại, vui lòng xác minh lại")
	}
	var result turnstileResponse
	if err = json.Unmarshal(body, &result); err != nil {
		log.Println("Phân tích kết quả xác minh Turnstile thất bại: ", err)
		return errors.New("Xác minh người dùng thất bại, vui lòng xác minh lại")
	}
	if !result.Success {
		log.Println("Xác minh Turnstile không đạt, error-codes: ", result.ErrorCodes)
		return errors.New("Xác minh người dùng không đạt, vui lòng xác minh lại")
	}
	return nil
}
