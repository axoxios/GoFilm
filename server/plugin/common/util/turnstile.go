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


var turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var turnstileHTTPClient = &http.Client{Timeout: 8 * time.Second}

type turnstileResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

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
