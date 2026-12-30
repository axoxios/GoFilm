package controller

import (
	"errors"
	"fmt"
	"server/logic"
	"server/model/system"
	"server/plugin/SystemInit"
	"server/plugin/common/util"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func ManageIndex(c *gin.Context) {
	system.SuccessOnlyMsg("Trung tâm quản trị", c)
	return
}


func SiteBasicConfig(c *gin.Context) {
	bc := logic.ML.GetSiteBasicConfig()
	bc.TurnstileSecretKey = ""
	system.Success(bc, "Lấy thông tin cơ bản của trang web thành công", c)
}

func ManageSiteBasicConfig(c *gin.Context) {
	system.Success(logic.ML.GetSiteBasicConfig(), "Lấy thông tin cơ bản của trang web thành công", c)
}

func UpdateSiteBasic(c *gin.Context) {
	bc := system.BasicConfig{}
	if err := c.ShouldBindJSON(&bc); err == nil {
		if !util.ValidDomain(bc.Domain) && !util.ValidIPHost(bc.Domain) {
			system.Failed("Định dạng tên miền không hợp lệ", c)
			return
		}
		if len(bc.SiteName) <= 0 {
			system.Failed("Tên trang web không được để trống", c)
			return
		}
		bc.PlayerURL = strings.TrimSpace(bc.PlayerURL)
		if !validPlayerURL(bc.PlayerURL) {
			system.Failed("Định dạng địa chỉ trình phát không hợp lệ, vui lòng nhập liên kết bắt đầu bằng http(s)", c)
			return
		}
		bc.TurnstileSiteKey = strings.TrimSpace(bc.TurnstileSiteKey)
		bc.TurnstileSecretKey = strings.TrimSpace(bc.TurnstileSecretKey)
		if (bc.TurnstileSiteKey == "") != (bc.TurnstileSecretKey == "") {
			system.Failed("Khóa trang và khóa bí mật của xác minh chống bot phải được điền cả hai hoặc để trống cả hai", c)
			return
		}
		if len(bc.TurnstileSiteKey) > 128 || len(bc.TurnstileSecretKey) > 128 {
			system.Failed("Độ dài khóa xác minh chống bot không hợp lệ, vui lòng sao chép lại khóa Cloudflare Turnstile", c)
			return
		}
	} else {
		system.Failed(fmt.Sprint("Tham số yêu cầu không hợp lệ:  ", err), c)
		return
	}

	if err := logic.ML.UpdateSiteBasic(bc); err != nil {
		system.Failed(fmt.Sprint("Cập nhật cấu hình trang web thất bại:  ", err), c)
		return
	}
	system.SuccessOnlyMsg("Cập nhật thành công", c)
}

func ResetSiteBasic(c *gin.Context) {
	SystemInit.BasicConfigInit()
	system.SuccessOnlyMsg("Đặt lại thông tin cấu hình thành công", c)
}


func BannerList(c *gin.Context) {
	bl := logic.ML.GetBanners()
	system.Success(bl, "Đặt lại thông tin cấu hình thành công", c)
}

func BannerFind(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		system.Failed("Lấy thông tin banner thất bại, ID không hợp lệ", c)
		return
	}
	bl := logic.ML.GetBanners()
	for _, b := range bl {
		if b.Id == id {
			system.Success(b, "Lấy thông tin banner thành công", c)
			return
		}
	}
	system.Failed("Lấy thông tin banner thất bại", c)
}

func BannerAdd(c *gin.Context) {
	var b system.Banner
	if err := c.ShouldBindJSON(&b); err != nil {
		system.Failed("Tham số banner không hợp lệ", c)
		return
	}
	b.Id = util.GenerateSalt()
	bl := logic.ML.GetBanners()
	if len(bl) > 6 {
		system.Failed("Số lượng banner tối đa là 6, không thể thêm banner mới", c)
		return
	}
	bl = append(bl, b)
	if err := logic.ML.SaveBanners(bl); err != nil {
		system.Failed(fmt.Sprintln("Thêm banner thất bại,", err), c)
		return
	}
	system.SuccessOnlyMsg("Thêm thông tin banner thành công", c)
}

func BannerUpdate(c *gin.Context) {
	var banner system.Banner
	if err := c.ShouldBindJSON(&banner); err != nil {
		system.Failed("Tham số banner không hợp lệ", c)
		return
	}
	bl := logic.ML.GetBanners()
	for i, b := range bl {
		if b.Id == banner.Id {
			bl[i] = banner
			if err := logic.ML.SaveBanners(bl); err != nil {
				system.Failed("Cập nhật thông tin banner thất bại", c)
			} else {
				system.SuccessOnlyMsg("Cập nhật thông tin banner thành công", c)
				return
			}

		}
	}
	system.Failed("Cập nhật thông tin banner thất bại, không tìm thấy banner tương ứng", c)
}

func BannerDel(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		system.Failed("Lấy thông tin banner thất bại, ID không hợp lệ", c)
		return
	}
	bl := logic.ML.GetBanners()
	for i, b := range bl {
		if b.Id == id {
			bl = append(bl[:i], bl[i+1:]...)
			_ = logic.ML.SaveBanners(bl)
			system.SuccessOnlyMsg("Xóa thông tin banner thành công", c)
			return
		}
	}
	system.Failed("Xóa thông tin banner thất bại", c)
}


func TopicManageList(c *gin.Context) {
	system.Success(system.GetTopics(), "Lấy danh sách chủ đề thành công", c)
}

func TopicFind(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Lấy thông tin chủ đề thất bại, ID không hợp lệ", c)
		return
	}
	topic := system.GetTopicById(uint(id))
	if topic == nil {
		system.Failed("Thông tin chủ đề không tồn tại", c)
		return
	}
	system.Success(topic, "Lấy thông tin chủ đề thành công", c)
}

func TopicAdd(c *gin.Context) {
	var t system.Topic
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số chủ đề không hợp lệ", c)
		return
	}
	if len(t.Name) <= 0 {
		system.Failed("Tên chủ đề không được để trống", c)
		return
	}
	t.ID = 0
	if err := system.SaveTopic(t); err != nil {
		system.Failed(fmt.Sprint("Thêm chủ đề thất bại: ", err), c)
		return
	}
	system.SuccessOnlyMsg("Thêm chủ đề thành công", c)
}

func TopicUpdate(c *gin.Context) {
	var t system.Topic
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số chủ đề không hợp lệ", c)
		return
	}
	if t.ID == 0 || len(t.Name) <= 0 {
		system.Failed("Cập nhật chủ đề thất bại, tham số chưa đầy đủ", c)
		return
	}
	if err := system.SaveTopic(t); err != nil {
		system.Failed(fmt.Sprint("Cập nhật chủ đề thất bại: ", err), c)
		return
	}
	system.SuccessOnlyMsg("Cập nhật chủ đề thành công", c)
}

func TopicDel(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Xóa thất bại, ID không hợp lệ", c)
		return
	}
	if err := system.DelTopic(uint(id)); err != nil {
		system.Failed(fmt.Sprint("Xóa chủ đề thất bại: ", err), c)
		return
	}
	system.SuccessOnlyMsg("Xóa chủ đề thành công", c)
}

func validPlayerURL(s string) bool {
	if s == "" {
		return true
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		return false
	}
	return util.ValidURL(strings.ReplaceAll(s, "{url}", "https://example.com/play.mp4"))
}

func validFilmSource(fs system.FilmSource) error {
	if len(fs.Name) <= 0 || len(fs.Name) > 20 {
		return errors.New("Tên nguồn không được để trống và không được dài quá 20 ký tự")
	}
	if !util.ValidURL(fs.Uri) {
		return errors.New("Định dạng liên kết nguồn không hợp lệ, vui lòng nhập URL đúng chuẩn")
	}
	if fs.ResultModel != system.JsonResult && fs.ResultModel != system.XmlResult {
		return errors.New("Loại API không hợp lệ, vui lòng gửi đúng loại API")
	}
	switch fs.CollectType {
	case system.CollectVideo, system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
		return nil
	default:
		return errors.New("Loại nguồn không hợp lệ, loại nguồn không xác định")
	}
}
