package system

import (
	"encoding/json"
	"errors"
	"log"
	"server/config"

	"github.com/robfig/cron/v3"
)


type FilmCollectTask struct {
	Id     string       `json:"id"`
	Ids    []string     `json:"ids"`
	Cid    cron.EntryID `json:"cid"`
	Time   int          `json:"time"`
	Spec   string       `json:"spec"`
	Model  int          `json:"model"`
	State  bool         `json:"state"`
	Remark string       `json:"remark"`
}

func getFilmTaskMap() map[string]FilmCollectTask {
	tMap := make(map[string]FilmCollectTask)
	if data := KVGet(config.FilmCrontabKey); len(data) > 0 {
		if err := json.Unmarshal([]byte(data), &tMap); err != nil {
			log.Println("Get FilmTaskMap Error: ", err)
			return make(map[string]FilmCollectTask)
		}
	}
	return tMap
}

func saveFilmTaskMap(tMap map[string]FilmCollectTask) error {
	data, _ := json.Marshal(tMap)
	return KVSet(config.FilmCrontabKey, string(data), config.ManageConfigExpired)
}

func SaveFilmTask(t FilmCollectTask) {
	tMap := getFilmTaskMap()
	tMap[t.Id] = t
	if err := saveFilmTaskMap(tMap); err != nil {
		log.Println("Save FilmTask Failed: ", err)
	}
}

func GetAllFilmTask() []FilmCollectTask {
	var tl []FilmCollectTask
	for _, v := range getFilmTaskMap() {
		tl = append(tl, v)
	}
	return tl
}

func GetFilmTaskById(id string) (FilmCollectTask, error) {
	tMap := getFilmTaskMap()
	if t, ok := tMap[id]; ok {
		return t, nil
	}
	return FilmCollectTask{}, errors.New(" The task does not exist ")
}

func UpdateFilmTask(t FilmCollectTask) {
	SaveFilmTask(t)
}

func DelFilmTask(id string) {
	tMap := getFilmTaskMap()
	delete(tMap, id)
	if err := saveFilmTaskMap(tMap); err != nil {
		log.Println("Delete FilmTask Failed: ", err)
	}
}

func ExistTask() bool {
	return len(getFilmTaskMap()) > 0
}
