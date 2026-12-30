package util

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/extensions"
)


var (
	Client = CreateClient()
)

type RequestInfo struct {
	Uri    string      `json:"uri"`
	Params url.Values  `json:"param"`
	Header http.Header `json:"header"`
	Resp   []byte      `json:"resp"`
	Err    string      `json:"err"`
	Context   context.Context `json:"-"`
	TaskToken string          `json:"-"`
}

func CopyRequestInfo(r RequestInfo) RequestInfo {
	newInfo := RequestInfo{Uri: r.Uri, Params: url.Values{}, Context: r.Context, TaskToken: r.TaskToken}

	for k, v := range r.Params {
		newInfo.Params[k] = append([]string(nil), v...)
	}
	return newInfo
}

var RefererUrl string
var refererMu sync.Mutex

const requestTimeout = 20 * time.Second

const respCtxKey = "respBody"

func CreateClient() *colly.Collector {
	c := colly.NewCollector()


	c.MaxDepth = 1
	c.AllowURLRevisit = true
	c.SetRequestTimeout(requestTimeout)
	extensions.RandomUserAgent(c)
	c.OnRequest(func(request *colly.Request) {
		request.Headers.Set("Content-Type", "application/json;charset=UTF-8")
		refererMu.Lock()
		referer := RefererUrl
		refererMu.Unlock()
		if !strings.Contains(referer, request.URL.Host) {
			referer = ""
		}
		request.Headers.Set("Referer", referer)
	})
	c.OnResponse(func(response *colly.Response) {
		if (response.StatusCode == 200 || (response.StatusCode >= 300 && response.StatusCode <= 399)) && len(response.Body) > 0 {
			body := make([]byte, len(response.Body))
			copy(body, response.Body)
			response.Ctx.Put(respCtxKey, body)
		}
		refererMu.Lock()
		RefererUrl = response.Request.URL.String()
		refererMu.Unlock()
	})
	c.OnError(func(response *colly.Response, err error) {
		log.Printf("Yêu cầu bất thường: URL: %s Error: %s\n", response.Request.URL, err)
	})
	return c
}

func doRequest(r *RequestInfo) ([]byte, error) {
	ctx := colly.NewContext()
	uri, err := BuildRequestURL(r.Uri, r.Params)
	if err != nil {
		return nil, err
	}
	if err := Client.Request(http.MethodGet, uri, nil, ctx, nil); err != nil {
		return nil, err
	}
	body, _ := ctx.GetAny(respCtxKey).([]byte)
	return body, nil
}

func ApiGet(r *RequestInfo) {
	body, err := doRequest(r)
	if err != nil {
		r.Err = FriendlyRequestError(err)
		log.Println("Lấy dữ liệu thất bại: ", err)
	}
	r.Resp = body
}

func ApiTest(r *RequestInfo) error {
	body, err := doRequest(r)
	r.Resp = body
	if err != nil {
		log.Println(err)
		return errors.New(FriendlyRequestError(err))
	}
	return nil
}

func FriendlyRequestError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "Client.Timeout") || strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "i/o timeout"):
		return fmt.Sprintf("Yêu cầu tới nguồn thu thập bị quá thời gian chờ (không phản hồi trong %s), hãy kiểm tra mạng máy chủ có truy cập được nguồn này không, khi cần hãy cấu hình proxy qua biến môi trường HTTPS_PROXY", requestTimeout)
	case strings.Contains(msg, "no such host"):
		return "Không phân giải được tên miền của nguồn thu thập, hãy kiểm tra địa chỉ giao diện hoặc cấu hình DNS của máy chủ"
	case strings.Contains(msg, "connection refused"):
		return "Nguồn thu thập từ chối kết nối, hãy kiểm tra địa chỉ giao diện có đúng không"
	case strings.Contains(msg, "certificate"):
		return "Xác thực chứng chỉ HTTPS của nguồn thu thập thất bại: " + msg
	}
	return msg
}

func setProxy(c *colly.Collector) {
	proxyUrl, _ := url.Parse("socks5://127.0.0.1:7890")
	c.WithTransport(&http.Transport{Proxy: http.ProxyURL(proxyUrl)})
}
