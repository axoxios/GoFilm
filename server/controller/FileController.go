package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"path/filepath"
	"server/config"
	"server/logic"
	"server/model/system"
	"server/plugin/common/util"
	"strconv"
)

func SingleUpload(c *gin.Context) {
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Tải lên thất bại, thông tin người dùng hiện tại không hợp lệ", c)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}

	fileName := fmt.Sprintf("%s/%s%s", config.FilmPictureUploadDir, util.RandomString(8), filepath.Ext(file.Filename))
	err = c.SaveUploadedFile(file, fileName)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}

	uc := v.(*system.UserClaims)
	link := logic.FileL.SingleFileUpload(fileName, int(uc.UserID))
	system.Success(link, "Tải lên thành công", c)

}

func MultipleUpload(c *gin.Context) {
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Tải lên thất bại, thông tin người dùng hiện tại không hợp lệ", c)
		return
	}
	form, err := c.MultipartForm()
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	files := form.File["files"]

	uc := v.(*system.UserClaims)

	var fileNames []string
	for _, file := range files {
		fileName := fmt.Sprintf("%s/%s%s", config.FilmPictureUploadDir, util.RandomString(8), filepath.Ext(file.Filename))
		err = c.SaveUploadedFile(file, fileName)
		if err != nil {
			system.Failed(err.Error(), c)
			return
		}
		fileNames = append(fileNames, logic.FileL.SingleFileUpload(fileName, int(uc.UserID)))
	}

	system.Success(fileNames, "Tải lên thành công", c)
}

func DelFile(c *gin.Context) {
	id, err := strconv.ParseUint(c.DefaultQuery("id", ""), 10, 64)
	if err != nil {
		system.Failed("Thao tác thất bại, không lấy được định danh tệp cần xóa", c)
		return
	}
	if e := logic.FileL.RemoveFileById(uint(id)); e != nil {
		system.Failed(fmt.Sprint("Xóa thất bại", e.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Đã xóa tệp", c)
}

func PhotoWall(c *gin.Context) {
	current, err := strconv.Atoi(c.DefaultQuery("current", "1"))
	if err != nil {
		system.Failed("Lấy dữ liệu hình ảnh theo trang thất bại, tham số phân trang không hợp lệ", c)
		return
	}
	page := system.Page{PageSize: 39, Current: current}
	pl := logic.FileL.GetPhotoPage(&page)
	system.Success(gin.H{"list": pl, "page": page}, "Lấy dữ liệu hình ảnh theo trang thành công", c)
}
