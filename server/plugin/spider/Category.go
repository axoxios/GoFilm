package spider

import (
	"fmt"
	"net/url"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/util"
	"sync"
)


type categoryResolver struct {
	master  bool
	saved   bool
	matcher *system.CategoryMatcher
	rules   map[int64]system.CategoryRule
	order   []int64
}

var resolverCache sync.Map

func newCategoryResolver(s *system.FilmSource) *categoryResolver {
	cr := &categoryResolver{master: s.Grade == system.MasterCollect, matcher: system.NewCategoryMatcher(), rules: map[int64]system.CategoryRule{}}
	if m := system.GetCategoryMapping(s.Id); m != nil {
		cr.saved = true
		for _, r := range m.Rules {
			cr.rules[r.RemoteId] = r
			cr.order = append(cr.order, r.RemoteId)
		}
	}
	return cr
}

func resolverFor(s *system.FilmSource) *categoryResolver {
	if v, ok := resolverCache.Load(s.Id); ok {
		return v.(*categoryResolver)
	}
	return newCategoryResolver(s)
}

func (cr *categoryResolver) skipped(remoteId int64) bool {
	r, ok := cr.rules[remoteId]
	if !ok {
		return false
	}
	if r.Skip {
		return true
	}
	if p, ok := cr.rules[r.RemotePid]; ok && r.RemotePid != r.RemoteId {
		return p.Skip
	}
	return false
}

func (cr *categoryResolver) target(remoteId, remotePid int64, remoteName string) *system.Category {
	parentName := ""
	if r, ok := cr.rules[remoteId]; ok {
		if r.LocalId > 0 {
			if c := cr.matcher.Find(r.LocalId); c != nil {
				return c
			}
		}
		remotePid, remoteName = r.RemotePid, r.RemoteName
	}
	if p, ok := cr.rules[remotePid]; ok {
		parentName = p.RemoteName
	}
	return cr.matcher.Match(remoteName, parentName)
}

func (cr *categoryResolver) filter(list []system.MovieDetail) ([]system.MovieDetail, int) {
	kept := list[:0]
	for _, md := range list {
		if cr.skipped(md.Cid) {
			continue
		}
		if cr.master {
			c := cr.target(md.Cid, md.Pid, md.CName)
			if c == nil || !cr.matcher.Visible(c) {
				continue
			}
			cr.matcher.Apply(&md, c)
		}
		kept = append(kept, md)
	}
	return kept, len(list) - len(kept)
}

type collectTarget struct {
	RemoteId int64
	Name     string
}

func (cr *categoryResolver) targets() []collectTarget {
	if !cr.saved {
		return nil
	}
	hasChild := map[int64]bool{}
	for _, r := range cr.rules {
		if r.RemotePid != r.RemoteId {
			hasChild[r.RemotePid] = true
		}
	}
	list := []collectTarget{}
	for _, id := range cr.order {
		r := cr.rules[id]
		if hasChild[id] || cr.skipped(id) {
			continue
		}
		name := r.RemoteName
		if cr.master {
			c := cr.target(r.RemoteId, r.RemotePid, r.RemoteName)
			if c == nil || !cr.matcher.Visible(c) {
				continue
			}
			if c.Name != r.RemoteName {
				name = r.RemoteName + " → " + c.Name
			}
		}
		list = append(list, collectTarget{RemoteId: id, Name: name})
	}
	return list
}

func GetRemoteClassList(s *system.FilmSource) ([]collect.FilmClass, error) {
	core := collectorFor(s)
	if core == nil {
		return nil, fmt.Errorf("Định dạng giao diện thu thập không được hỗ trợ: %d", s.ResultModel)
	}
	return core.GetClassList(util.RequestInfo{Uri: s.Uri, Params: url.Values{}})
}
