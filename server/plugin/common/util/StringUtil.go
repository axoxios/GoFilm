package util

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"
)

func GenerateUUID() (uuid string) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		log.Fatal(err)
	}
	uuid = fmt.Sprintf("%X-%X-%X-%X-%X",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
	return
}

func RandomString(length int) (uuid string) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		log.Fatal(err)
	}
	uuid = fmt.Sprintf("%x", b)
	return
}

func GenerateSalt() (uuid string) {
	b := make([]byte, 8)
	_, err := rand.Read(b)
	if err != nil {
		log.Fatal(err)
	}
	uuid = fmt.Sprintf("%X", b)
	return
}

func PasswordEncrypt(password, salt string) string {
	b := []byte(fmt.Sprint(password, salt))
	var r [16]byte
	for i := 0; i < 3; i++ {
		r = md5.Sum(b)
		b = []byte(hex.EncodeToString(r[:]))
	}
	return hex.EncodeToString(r[:])
}

func ParsePriKeyBytes(buf []byte) (any, error) {
	p := &pem.Block{}
	p, buf = pem.Decode(buf)
	if p == nil {
		return nil, errors.New("private key parse  error")
	}
	return x509.ParsePKCS8PrivateKey(p.Bytes)
}

func ParsePubKeyBytes(buf []byte) (any, error) {
	p, _ := pem.Decode(buf)
	if p == nil {
		return nil, errors.New("parse publicKey content nil")
	}
	pubKey, err := x509.ParsePKIXPublicKey(p.Bytes)
	if err != nil {
		return nil, errors.New("x509.ParsePKIXPublicKey error")
	}
	return pubKey, nil
}

func ValidDomain(s string) bool {
	return regexp.MustCompile(`^(http|https)://[a-zA-Z0-9]+(\.[a-zA-Z0-9]+)*\.[a-z]{2,6}(:[0-9]{1,5})?$`).MatchString(s)
}

func ValidIPHost(s string) bool {
	return regexp.MustCompile(`^(http|https)://(\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3})(:[0-9]{1,5})?$`).MatchString(s)
}

func ValidURL(s string) bool {
	_, err := url.ParseRequestURI(s)
	if err != nil {
		return false
	}
	return true
}

func ValidPwd(s string) error {
	if len(s) < 8 || len(s) > 12 {
		return fmt.Errorf("Độ dài mật khẩu không đúng quy định, phải từ 8 đến 10 ký tự")
	}
	num := `[0-9]{1}`
	l := `[a-z]{1}`
	u := `[A-Z]{1}`
	symbol := `[!@#~$%^&*()+|_]{1}`
	if b, err := regexp.MatchString(num, s); !b || err != nil {
		return errors.New("Mật khẩu phải chứa chữ số")
	}
	if b, err := regexp.MatchString(l, s); !b || err != nil {
		return errors.New("Mật khẩu phải chứa chữ thường")
	}
	if b, err := regexp.MatchString(u, s); !b || err != nil {
		return errors.New("Mật khẩu phải chứa chữ hoa")
	}
	if b, err := regexp.MatchString(symbol, s); !b || err != nil {
		return errors.New("Mật khẩu phải chứa ký tự đặc biệt")
	}
	return nil
}

func TruncateBySep(s string, limit int) string {
	if len(s) <= 0 || limit <= 0 {
		return ""
	}
	s = regexp.MustCompile(`[$&#%]`).ReplaceAllString(s, ",")
	parts := strings.Split(s, ",")
	if len(parts) <= limit {
		return strings.Join(parts, ",")
	}
	return strings.Join(parts[:limit], ",")
}

var cleanFilmNoisePatterns = []string{
	`第[零一二三四五六七八九十\d]+季`, `第[零一二三四五六七八九十\d]+话`, `第[零一二三四五六七八九十\d]+集`,
	`Season\s*\d+`, `S\d+`, `Ep\.?\s*\d+`, `\d{1,3}\s*(话|集)`,
	`(?:Phần|Phan|Mùa|Mua|Tập|Tap)\s*\d+`,
	`Bản điện ảnh`, `Bản chiếu rạp`, `Vietsub`, `Thuyết minh`, `Lồng tiếng`,
	`Trọn bộ`, `Hoàn tất`, `Hoàn thành`, `Cập nhật`,
	`剧场版`, `电影版`, `OVA`, `OAD`, `SP`, `特别篇`, `总集篇`, `外传`, `终章`,
	`\d{3,4}[Pp]`, `HDCAM`, `HDTS`, `HD`, `FHD`, `UHD`, `4K`, `BD`, `BluRay`, `BDRip`, `HEVC`, `H264`, `H265`, `CAM`, `TS`,
	`GB`, `MB`, `MP4`, `MKV`, `AVI`, `RMVB`,
	`字幕组`, `新版`, `重制版`, `连载`, `更新`, `全集`, `合集`,
	`Uncensored`, `NoCen`, `Dubbed`, `Subbed`, `Raw`, `生肉`, `熟肉`,
}

var (
	reCleanFilmSuffix  = regexp.MustCompile(`(?i)(?:\s+|\.+|_+|\-+|\(|\[|【|（)(?:` + strings.Join(cleanFilmNoisePatterns, "|") + `)(?:\b|$|\s).*$`)
	reCleanFilmRoman   = regexp.MustCompile(`\s+(?:II|III|IV|V|VI|VII|VIII|IX|X)\s*$`)
	reCleanFilmZhi     = regexp.MustCompile(`(?i)\s*之\s*(?:` + strings.Join(cleanFilmNoisePatterns, "|") + `).*$`)
	reCleanFilmTrail   = regexp.MustCompile(`\s+$`)
)

func CleanFilmName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	cleaned := reCleanFilmSuffix.ReplaceAllString(trimmed, "")
	cleaned = reCleanFilmZhi.ReplaceAllString(cleaned, "")
	cleaned = reCleanFilmRoman.ReplaceAllString(cleaned, "")
	cleaned = strings.TrimRight(cleaned, " \t\n\r._-])(（【[：:")
	cleaned = reCleanFilmTrail.ReplaceAllString(cleaned, "")
	if cleaned == "" {
		return trimmed
	}
	return cleaned
}

func FormatSpecialChar(src string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '#', '/', '$', '&', '%', '^', '*', '-':
			return ','
		default:
			return r
		}
	}, src)
}
