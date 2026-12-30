package system

import (
	"encoding/json"
	"log"
	"server/plugin/common/vi"
	"time"
)


const categoryMappingKeyPrefix = "collect.category.map."

type CategoryRule struct {
	RemoteId   int64  `json:"remoteId"`
	RemotePid  int64  `json:"remotePid"`
	RemoteName string `json:"remoteName"`
	LocalId    int64  `json:"localId"`
	Skip       bool   `json:"skip"`
}

type CategoryMapping struct {
	SourceId  string         `json:"sourceId"`
	Rules     []CategoryRule `json:"rules"`
	UpdatedAt int64          `json:"updatedAt"`
}

func GetCategoryMapping(sourceId string) *CategoryMapping {
	data := KVGet(categoryMappingKeyPrefix + sourceId)
	if len(data) == 0 {
		return nil
	}
	var m CategoryMapping
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		log.Println("GetCategoryMapping Error: ", err)
		return nil
	}
	return &m
}

func SaveCategoryMapping(m CategoryMapping) error {
	m.UpdatedAt = time.Now().Unix()
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return KVSet(categoryMappingKeyPrefix+m.SourceId, string(data), 0)
}

func DelCategoryMapping(sourceId string) {
	KVDel(categoryMappingKeyPrefix + sourceId)
}


func categoryKey(name string) string {
	return vi.CategoryKey(name)
}

type CategoryMatcher struct {
	byId  map[int64]*Category
	byKey map[string][]*Category
}

func NewCategoryMatcher() *CategoryMatcher {
	m := &CategoryMatcher{byId: map[int64]*Category{}, byKey: map[string][]*Category{}}
	for _, t := range GetCategoryTree().Children {
		m.add(t.Category)
		for _, c := range t.Children {
			m.add(c.Category)
		}
	}
	return m
}

func (m *CategoryMatcher) add(c *Category) {
	if c == nil {
		return
	}
	m.byId[c.Id] = c
	k := categoryKey(c.Name)
	m.byKey[k] = append(m.byKey[k], c)
}

func (m *CategoryMatcher) Empty() bool {
	return len(m.byId) == 0
}

func (m *CategoryMatcher) Find(id int64) *Category {
	return m.byId[id]
}

func (m *CategoryMatcher) Visible(c *Category) bool {
	if c == nil || !c.Show {
		return false
	}
	if p, ok := m.byId[c.Pid]; ok && c.Pid != c.Id {
		return p.Show
	}
	return true
}

func (m *CategoryMatcher) Match(name, parentName string) *Category {
	list := m.byKey[categoryKey(name)]
	if len(list) == 0 {
		return nil
	}
	if len(list) > 1 && parentName != "" {
		pk := categoryKey(parentName)
		for _, c := range list {
			if p, ok := m.byId[c.Pid]; ok && categoryKey(p.Name) == pk {
				return c
			}
		}
	}
	return list[0]
}

func (m *CategoryMatcher) Apply(md *MovieDetail, c *Category) {
	md.Cid = c.Id
	md.CName = c.Name
	if _, ok := m.byId[c.Pid]; ok {
		md.Pid = c.Pid
	} else {
		md.Pid = c.Id
	}
}
