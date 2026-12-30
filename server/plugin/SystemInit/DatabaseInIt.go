package SystemInit

import (
	"log"
	"server/model/system"
	"server/plugin/db"
)

func TableInIt() {
	system.CreateSysConfigTable()
	system.CreateSearchTagTable()
	system.CreateUserTable()
	system.CreateUserTokenTable()
	system.InitAdminAccount()
	system.CreateSearchTable()
	system.CreateMovieDetailTable()
	system.CreateSlaveMovieInfoTable()
	system.CreateFileTable()
	system.CreatePictureQueueTable()
	system.CreateFailureRecordTable()
	system.CreateTopicTable()
	system.CreateActivityTables()
	log.Printf("Database(%s) tables initialized", db.Driver)
}
