package system

import (
	"encoding/json"
	"log"
	"server/config"
)

type Category struct {
	Id   int64  `json:"id"`
	Pid  int64  `json:"pid"`
	Name string `json:"name"`
	Show bool   `json:"show"`
}

type CategoryTree struct {
	*Category
	Children []*CategoryTree `json:"children"`
}


func SaveCategoryTree(tree *CategoryTree) error {
	data, _ := json.Marshal(tree)
	return KVSet(config.CategoryTreeKey, string(data), config.FilmExpired)
}

func GetCategoryTree() CategoryTree {
	tree := CategoryTree{}
	data := KVGet(config.CategoryTreeKey)
	if len(data) > 0 {
		if err := json.Unmarshal([]byte(data), &tree); err != nil {
			log.Println("GetCategoryTree Error: ", err)
		}
	}
	if tree.Category == nil {
		tree.Category = &Category{Id: 0, Pid: -1, Name: "Danh mục", Show: true}
	}
	return tree
}

func ExistsCategoryTree() bool {
	return KVExists(config.CategoryTreeKey)
}

func GetChildrenTree(id int64) []*CategoryTree {
	tree := GetCategoryTree()
	for _, t := range tree.Children {
		if t.Id == id {
			return t.Children
		}
	}
	return nil

}

func GetRevealCategoryList() []*CategoryTree {
	var cl []*CategoryTree
	for _, t := range GetCategoryTree().Children {
		if t.Show {
			for _, c := range t.Children {
				if c.Show {
					cl = append(cl, c)
				}
			}
		}
	}
	return cl
}
