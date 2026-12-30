package logic

import (
	"server/model/system"
)

type ManageLogic struct {
}

var ML *ManageLogic

func (ml *ManageLogic) GetSiteBasicConfig() system.BasicConfig {
	return system.GetSiteBasic()
}

func (ml *ManageLogic) UpdateSiteBasic(c system.BasicConfig) error {
	return system.SaveSiteBasic(c)
}

func (ml *ManageLogic) GetBanners() system.Banners {
	return system.GetBanners()
}

func (ml *ManageLogic) SaveBanners(bl system.Banners) error {
	return system.SaveBanners(bl)
}
