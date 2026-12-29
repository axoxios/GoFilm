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

// ------------------------------------------------------ Cấu hình cơ bản của trang ------------------------------------------------------

// SiteBasicConfig  网站基本配置(前台), Turnstile 私有密钥只在服务端使用, 不下发
func SiteBasicConfig(c *gin.Context) {
	bc := logic.ML.GetSiteBasicConfig()
	bc.TurnstileSecretKey = ""
	system.Success(bc, "Lấy thông tin cơ bản của trang web thành công", c)
}

// ManageSiteBasicConfig 网站基本配置(后台), 含人机校验私有密钥
func ManageSiteBasicConfig(c *gin.Context) {
	system.Success(logic.ML.GetSiteBasicConfig(), "Lấy thông tin cơ bản của trang web thành công", c)
}

// UpdateSiteBasic 更新网站配置信息
func UpdateSiteBasic(c *gin.Context) {
	// 获取请求参数 && 校验关键配置项
	bc := system.BasicConfig{}
	if err := c.ShouldBindJSON(&bc); err == nil {
		// 对参数进行校验
		if !util.ValidDomain(bc.Domain) && !util.ValidIPHost(bc.Domain) {
			system.Failed("Định dạng tên miền không hợp lệ", c)
			return
		}
		if len(bc.SiteName) <= 0 {
			system.Failed("Tên trang web không được để trống", c)
			return
		}
		// 播放器地址允许留空(使用内置入口), 非空时必须是 http(s) 链接
		bc.PlayerURL = strings.TrimSpace(bc.PlayerURL)
		if !validPlayerURL(bc.PlayerURL) {
			system.Failed("Định dạng địa chỉ trình phát không hợp lệ, vui lòng nhập liên kết bắt đầu bằng http(s)", c)
			return
		}
		// 人机校验的两个密钥必须成对配置, 只填一半会导致注册页没有组件或服务端无法校验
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

	// 保存更新后的配置信息
	if err := logic.ML.UpdateSiteBasic(bc); err != nil {
		system.Failed(fmt.Sprint("Cập nhật cấu hình trang web thất bại:  ", err), c)
		return
	}
	system.SuccessOnlyMsg("Cập nhật thành công", c)
}

// ResetSiteBasic 重置网站配置信息为初始化状态
func ResetSiteBasic(c *gin.Context) {
	// 执行配置初始化方法直接覆盖当前基本配置信息
	SystemInit.BasicConfigInit()
	system.SuccessOnlyMsg("Đặt lại thông tin cấu hình thành công", c)
}

// ------------------------------------------------------ Cấu hình dữ liệu banner ------------------------------------------------------

// BannerList 获取轮播图数据
func BannerList(c *gin.Context) {
	bl := logic.ML.GetBanners()
	system.Success(bl, "Đặt lại thông tin cấu hình thành công", c)
}

// BannerFind 返回ID对应的横幅信息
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

// BannerAdd  添加海报数据
func BannerAdd(c *gin.Context) {
	var b system.Banner
	if err := c.ShouldBindJSON(&b); err != nil {
		system.Failed("Tham số banner không hợp lệ", c)
		return
	}
	// 为新增的banner生成Id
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

// BannerUpdate  更新海报数据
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

// BannerDel 删除海报数据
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

// ------------------------------------------------------ Bộ sưu tập chuyên đề ------------------------------------------------------

// TopicManageList danh sách bộ sưu tập chuyên đề (kèm số phim liên quan)
func TopicManageList(c *gin.Context) {
	system.Success(system.GetTopics(), "Lấy danh sách chuyên đề thành công", c)
}

// TopicFind 获取ID对应的专题信息
func TopicFind(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Lấy thông tin chuyên đề thất bại, ID không hợp lệ", c)
		return
	}
	topic := system.GetTopicById(uint(id))
	if topic == nil {
		system.Failed("Thông tin chuyên đề không tồn tại", c)
		return
	}
	system.Success(topic, "Lấy thông tin chuyên đề thành công", c)
}

// TopicAdd 添加专题
func TopicAdd(c *gin.Context) {
	var t system.Topic
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số chuyên đề không hợp lệ", c)
		return
	}
	if len(t.Name) <= 0 {
		system.Failed("Tên chuyên đề không được để trống", c)
		return
	}
	t.ID = 0
	if err := system.SaveTopic(t); err != nil {
		system.Failed(fmt.Sprint("Thêm chuyên đề thất bại: ", err), c)
		return
	}
	system.SuccessOnlyMsg("Thêm chuyên đề thành công", c)
}

// TopicUpdate 更新专题
func TopicUpdate(c *gin.Context) {
	var t system.Topic
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số chuyên đề không hợp lệ", c)
		return
	}
	if t.ID == 0 || len(t.Name) <= 0 {
		system.Failed("Cập nhật chuyên đề thất bại, tham số chưa đầy đủ", c)
		return
	}
	if err := system.SaveTopic(t); err != nil {
		system.Failed(fmt.Sprint("Cập nhật chuyên đề thất bại: ", err), c)
		return
	}
	system.SuccessOnlyMsg("Cập nhật chuyên đề thành công", c)
}

// TopicDel 删除专题
func TopicDel(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Xóa thất bại, ID không hợp lệ", c)
		return
	}
	if err := system.DelTopic(uint(id)); err != nil {
		system.Failed(fmt.Sprint("Xóa chuyên đề thất bại: ", err), c)
		return
	}
	system.SuccessOnlyMsg("Xóa chuyên đề thành công", c)
}

// ------------------------------------------------------ Kiểm tra tham số ------------------------------------------------------
// validPlayerURL 校验播放器地址, 空值表示使用内置入口; 只接受 http(s), 含 {url} 占位时先替换为合法链接再校验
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
	// 资源名称不能为空 且长度不能超过20
	if len(fs.Name) <= 0 || len(fs.Name) > 20 {
		return errors.New("Tên nguồn không được để trống và không được dài quá 20 ký tự")
	}
	// Uri 采集链接测试格式
	if !util.ValidURL(fs.Uri) {
		return errors.New("Định dạng liên kết nguồn không hợp lệ, vui lòng nhập URL đúng chuẩn")
	}
	// 校验接口类型是否是 JSON || XML
	if fs.ResultModel != system.JsonResult && fs.ResultModel != system.XmlResult {
		return errors.New("Loại API không hợp lệ, vui lòng gửi đúng loại API")
	}
	// 校验采集类型是否符合规范
	switch fs.CollectType {
	case system.CollectVideo, system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
		return nil
	default:
		return errors.New("Loại nguồn không hợp lệ, loại nguồn không xác định")
	}
}
