package spider

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"server/config"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/common/util"
	"server/plugin/common/vi"
	"strconv"
	"strings"
	"sync"
	"time"
)



func buildDefaultCategoryTree() (*system.CategoryTree, map[string]int64, map[int64]bool) {
	root := &system.CategoryTree{
		Category: &system.Category{Id: 0, Pid: -1, Name: "Tất cả", Show: true},
		Children: make([]*system.CategoryTree, 0, 4),
	}
	canonicalID := make(map[string]int64)
	usedIDs := map[int64]bool{0: true}
	for _, grp := range vi.DefaultCategoryTree() {
		gNode := &system.CategoryTree{
			Category: &system.Category{Id: grp.Id, Pid: 0, Name: grp.Name, Show: grp.Show},
			Children: make([]*system.CategoryTree, 0, len(grp.Children)),
		}
		usedIDs[grp.Id] = true
		canonicalID[vi.CategoryKey(grp.Name)] = grp.Id
		for _, ch := range grp.Children {
			cNode := &system.CategoryTree{
				Category: &system.Category{Id: ch.Id, Pid: grp.Id, Name: ch.Name, Show: ch.Show},
			}
			usedIDs[ch.Id] = true
			canonicalID[vi.CategoryKey(ch.Name)] = ch.Id
			gNode.Children = append(gNode.Children, cNode)
		}
		root.Children = append(root.Children, gNode)
	}
	return root, canonicalID, usedIDs
}

func nextFreeCategoryID(preferred int64, used map[int64]bool) int64 {
	id := preferred
	if id <= 0 || used[id] {
		id = 2000
		for used[id] {
			id++
		}
	}
	used[id] = true
	return id
}

func CollectCategory(s *system.FilmSource) error {
	core := collectorFor(s)
	if core == nil {
		return errors.New("Định dạng giao diện thu thập không được hỗ trợ")
	}
	remoteTree, err := core.GetCategoryTree(util.RequestInfo{Uri: s.Uri, Params: url.Values{}})
	if err != nil {
		log.Println("GetCategoryTree Error: ", err)
		return fmt.Errorf("Lấy danh mục phim thất bại: %w", err)
	}

	merged, canonicalID, usedIDs := buildDefaultCategoryTree()
	var rules []system.CategoryRule
	findGroup := func(id int64) *system.CategoryTree {
		for _, g := range merged.Children {
			if g.Id == id {
				return g
			}
			for _, c := range g.Children {
				if c.Id == id {
					return g
				}
			}
		}
		return nil
	}

	if remoteTree != nil {
		for _, parent := range remoteTree.Children {
			if parent == nil || parent.Category == nil || strings.TrimSpace(parent.Name) == "" {
				continue
			}
			var targetParent *system.CategoryTree
			if norm, ok := vi.NormalizeCategory(parent.Name); ok {
				if localID, exists := canonicalID[vi.CategoryKey(norm)]; exists {
					rules = append(rules, system.CategoryRule{
						RemoteId: parent.Id, RemotePid: 0, RemoteName: parent.Name, LocalId: localID,
					})
					targetParent = findGroup(localID)
				}
			} else {
				log.Printf("[WARN] Unmapped category: source=%q id=%d pid=%d name=%q", s.Id, parent.Id, parent.Pid, parent.Name)
				newID := nextFreeCategoryID(parent.Id, usedIDs)
				targetParent = &system.CategoryTree{
					Category: &system.Category{Id: newID, Pid: 0, Name: strings.TrimSpace(parent.Name), Show: parent.Show},
				}
				merged.Children = append(merged.Children, targetParent)
				rules = append(rules, system.CategoryRule{
					RemoteId: parent.Id, RemotePid: 0, RemoteName: parent.Name, LocalId: newID,
				})
			}

			for _, child := range parent.Children {
				if child == nil || child.Category == nil || strings.TrimSpace(child.Name) == "" {
					continue
				}
				if norm, ok := vi.NormalizeCategoryWithParent(child.Name, parent.Name); ok {
					if localID, exists := canonicalID[vi.CategoryKey(norm)]; exists {
						rules = append(rules, system.CategoryRule{
							RemoteId: child.Id, RemotePid: parent.Id, RemoteName: child.Name, LocalId: localID,
						})
						continue
					}
				}
				log.Printf("[WARN] Unmapped category: source=%q id=%d pid=%d name=%q", s.Id, child.Id, parent.Id, child.Name)
				newID := nextFreeCategoryID(child.Id, usedIDs)
				attachParent := targetParent
				if attachParent == nil {
					merged.Children = append(merged.Children, &system.CategoryTree{
						Category: &system.Category{Id: newID, Pid: 0, Name: strings.TrimSpace(child.Name), Show: child.Show},
					})
				} else {
					attachParent.Children = append(attachParent.Children, &system.CategoryTree{
						Category: &system.Category{Id: newID, Pid: attachParent.Id, Name: strings.TrimSpace(child.Name), Show: child.Show},
					})
				}
				rules = append(rules, system.CategoryRule{
					RemoteId: child.Id, RemotePid: parent.Id, RemoteName: child.Name, LocalId: newID,
				})
			}
		}
	}

	if err = system.SaveCategoryTree(merged); err != nil {
		log.Println("SaveCategoryTree Error: ", err)
		return fmt.Errorf("Lưu danh mục phim thất bại: %w", err)
	}
	if s.Id != "" && len(rules) > 0 {
		if err = system.SaveCategoryMapping(system.CategoryMapping{SourceId: s.Id, Rules: rules}); err != nil {
			log.Printf("[WARN] SaveCategoryMapping failed for source=%q: %v", s.Id, err)
		}
	}
	return nil
}

func prepareCollect(id string, h int) (*system.FilmSource, *CollectProgress, error) {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return nil, nil, errors.New("Thông tin nguồn thu thập không tồn tại")
	}
	if !s.State {
		return nil, nil, errors.New("Nguồn thu thập đã bị tắt")
	}
	if collectorFor(s) == nil || s.CollectType != system.CollectVideo {
		return nil, nil, errors.New("Định dạng giao diện thu thập hoặc loại tài nguyên không được hỗ trợ")
	}
	if util.IsJuliangAPI(s.Uri) && h > 168 {
		return nil, nil, errors.New("Thu thập tăng dần Juliang chỉ hỗ trợ 1..168 giờ gần nhất; hãy điều chỉnh thời lượng thu thập hoặc tác vụ định kỳ")
	}
	if h == 0 {
		return nil, nil, errors.New("Tham số thời lượng thu thập không hợp lệ, không thể bằng 0")
	}
	params := url.Values{}
	if h > 0 {
		params.Set("h", strconv.Itoa(h))
	}
	if _, err := util.BuildRequestURL(s.Uri, params); err != nil {
		return nil, nil, err
	}
	task, err := startProgress(s.Id, s.Name, h)
	return s, task, err
}

func StartCollectAsync(id string, h int) error {
	s, task, err := prepareCollect(id, h)
	if err != nil {
		return err
	}
	go func() {
		if err := runCollect(s, h, task); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("Tác vụ thu thập của nguồn [%s] thực thi thất bại: %s", id, err)
		}
	}()
	return nil
}

func HandleCollectRefine(id string, h int) error {
	s, task, err := prepareCollect(id, h)
	if err != nil {
		return err
	}
	return runCollect(s, h, task)
}

func runCollect(s *system.FilmSource, h int, task *CollectProgress) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("Tác vụ thu thập kết thúc bất thường: %v", e)
		}
		finishProgress(s.Id, task.TaskToken, err)
	}()
	return handleCollect(s, h, task)
}

func handleCollect(s *system.FilmSource, h int, task *CollectProgress) error {
	ctx, token := task.ctx, task.TaskToken
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.Grade == system.MasterCollect && !system.ExistsCategoryTree() {
		setStage(s.Id, token, "Đang lấy danh mục phim")
		if err := CollectCategory(s); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if h < 0 {
			if s.Grade == system.MasterCollect {
				system.AddSearchIndex()
				system.AddMovieDetailIndex()
			} else {
				system.AddSlaveMovieInfoIndex()
			}
		}
		ClearCache()
	}()
	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}, Context: ctx, TaskToken: token}
	if h < 0 {
		setStage(s.Id, token, "Đang dọn dữ liệu cũ")
		if s.Grade == system.MasterCollect {
			system.FilmZero()
			system.ResetSlaveMovieInfoTable()
		} else {
			system.DelSlaveInfoBySid(s.Id)
		}
	} else {
		r.Params.Set("h", fmt.Sprint(h))
	}
	switch s.CollectType {
	case system.CollectVideo:
		cr := newCategoryResolver(s)
		resolverCache.Store(s.Id, cr)
		defer resolverCache.Delete(s.Id)
		if cr.master && cr.matcher.Empty() {
			return errors.New("Trang chưa có danh mục phim, hãy khởi tạo danh mục của trang trong «Ánh xạ danh mục» của nguồn này trước")
		}
		if targets := cr.targets(); targets != nil {
			if len(targets) == 0 {
				return errors.New("Không có danh mục nào cần thu thập, hãy kiểm tra «Ánh xạ danh mục» của nguồn này: các danh mục đều bị đặt không thu thập, hoặc chưa khớp với danh mục đang hiển thị của trang")
			}
			for _, t := range targets {
				if err := ctx.Err(); err != nil {
					return err
				}
				setStage(s.Id, token, fmt.Sprintf("Đang thu thập danh mục «%s»", t.Name))
				r.Params.Set("t", fmt.Sprint(t.RemoteId))
				if err := collectPages(s, r); err != nil {
					return err
				}
			}
		} else {
			setStage(s.Id, token, "Đang thu thập phim")
			if err := collectPages(s, r); err != nil {
				return err
			}
		}

		if err := ctx.Err(); err != nil {
			return err
		}
		if s.Grade == system.MasterCollect && s.SyncPictures {
			setStage(s.Id, token, "Đang đồng bộ hình ảnh")
			system.SyncFilmPictureContext(ctx)
		}
		return ctx.Err()

	case system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
		log.Println("Chức năng thu thập này chưa mở!!!")
		return errors.New("Chức năng thu thập này chưa mở")
	}
	return nil
}

func collectPages(s *system.FilmSource, r util.RequestInfo) error {
	ctx := requestContext(r)
	core := collectorFor(s)
	if core == nil {
		return errors.New("Định dạng giao diện thu thập không được hỗ trợ")
	}
	var pageCount int
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		if !admitCollect(s.Id, r.TaskToken) {
			return context.Canceled
		}
		pageCount, err = core.GetPageCount(r)
		if err == nil {
			break
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("Lấy thông tin phân trang thất bại: %w", err)
	}
	addTotal(s.Id, r.TaskToken, pageCount)
	if s.Interval <= 500 && pageCount > config.MAXGoroutine*5 {
		return collectFilmMT(pageCount, s, r)
	}
	for i := 1; i <= pageCount; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.Params.Set("pg", fmt.Sprint(i))
		if err := collectFilmRefine(s, r); errors.Is(err, context.Canceled) {
			return err
		}
		if s.Interval > 500 && i < pageCount {
			timer := time.NewTimer(time.Duration(s.Interval) * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return ctx.Err()
}

func requestContext(r util.RequestInfo) context.Context {
	if r.Context != nil {
		return r.Context
	}
	return context.Background()
}

func collectFilmRefine(s *system.FilmSource, r util.RequestInfo) (err error) {
	if !admitCollect(s.Id, r.TaskToken) {
		return context.Canceled
	}
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("Xử lý trang phim bất thường: %v", e)
		}
		pageDone(s.Id, r.TaskToken, err)
		if err != nil {
			h := -1
			if r.Params.Get("h") != "" {
				h, _ = strconv.Atoi(r.Params.Get("h"))
			}
			if h > 2 || h < 0 {
				system.SaveFailureRecord(system.FailureRecord{OriginId: s.Id, OriginName: s.Name,
					Uri: s.Uri, Params: r.Params.Encode(), Hour: h, Cause: err.Error(), Status: 1})
			}
			log.Println("Thu thập trang phim thất bại:", err)
		}
	}()
	core := collectorFor(s)
	if core == nil {
		return errors.New("Định dạng giao diện thu thập không được hỗ trợ")
	}
	list, err := core.GetFilmDetail(r)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		return errors.New("Dữ liệu phim nguồn thu thập trả về trống")
	}
	list, dropped := resolverFor(s).filter(list)
	addSkipped(s.Id, r.TaskToken, dropped)
	if len(list) == 0 {
		return nil
	}
	switch s.Grade {
	case system.MasterCollect:
		for i := range list {
			list[i].SourceID = s.Id
		}
		if err = system.UpsertMovieDetails(list); err != nil {
			return err
		}
		if s.SyncPictures {
			return system.SaveVirtualPic(conver.ConvertVirtualPicture(list))
		}
	case system.SlaveCollect:
		return system.UpdateSitePlayList(s.Id, list)
	}
	return nil
}

func collectFilmMT(capacity int, s *system.FilmSource, r util.RequestInfo) error {
	ctx := requestContext(r)
	var mu sync.Mutex
	next := 1
	var wg sync.WaitGroup
	for i := 0; i < config.MAXGoroutine; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				mu.Lock()
				pg := next
				next++
				mu.Unlock()
				if pg > capacity {
					return
				}
				requestInfo := util.CopyRequestInfo(r)
				requestInfo.Params.Set("pg", fmt.Sprint(pg))
				if err := collectFilmRefine(s, requestInfo); errors.Is(err, context.Canceled) {
					return
				}
			}
		}()
	}
	wg.Wait()
	return ctx.Err()
}

func BatchCollect(h int, ids ...string) {
	for _, id := range ids {
		if fs := system.FindCollectSourceById(id); fs != nil && fs.State {
			if err := StartCollectAsync(fs.Id, h); err != nil {
				log.Println(err)
			}
		}
	}
}

func AutoCollect(h int) {
	for _, s := range system.GetCollectSourceList() {
		if s.State {
			if err := HandleCollectRefine(s.Id, h); err != nil {
				log.Println(err)
			}
		}
	}
}

func ClearSpider() {
	system.FilmZero()
}

func StarZero(h int) {
	system.FilmZero()
	AutoCollect(h)
}

func CollectSingleFilm(ids string) {
	fl := system.GetCollectSourceList()
	for _, f := range fl {
		if f.Grade == system.MasterCollect && f.State {
			collectFilmById(ids, &f)
			return
		}
	}
}

func collectFilmById(ids string, s *system.FilmSource) {
	var values []string
	for _, id := range strings.Split(ids, ",") {
		if id = strings.TrimSpace(id); id != "" {
			values = append(values, id)
		}
	}
	for start := 0; start < len(values); start += 50 {
		end := start + 50
		if end > len(values) {
			end = len(values)
		}
		collectFilmIDBatch(strings.Join(values[start:end], ","), s)
	}
}

func collectFilmIDBatch(ids string, s *system.FilmSource) {
	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
	r.Params.Set("pg", "1")
	r.Params.Set("ids", ids)
	core := collectorFor(s)
	if core == nil || !admitCollect(s.Id, "") {
		log.Println("Bỏ qua cập nhật từng phim: định dạng giao diện không hợp lệ hoặc nguồn này đã có tác vụ thu thập")
		return
	}
	list, err := core.GetFilmDetail(r)
	if err != nil || len(list) <= 0 {
		log.Println("GetMovieDetail Error: ", err)
		return
	}
	if list, _ = resolverFor(s).filter(list); len(list) == 0 {
		log.Println("CollectSingleFilm: danh mục của phim chưa được ánh xạ hoặc đã đặt không thu thập")
		return
	}
	switch s.Grade {
	case system.MasterCollect:
		for i := range list {
			list[i].SourceID = s.Id
		}
		if err = system.BatchUpdateDetails(list); err != nil {
			log.Println("SaveDetails Error: ", err)
			return
		}
		ClearCache()
		if s.SyncPictures {
			if err = system.SaveVirtualPic(conver.ConvertVirtualPicture(list)); err != nil {
				log.Println("SaveVirtualPic Error: ", err)
			}
		}
	case system.SlaveCollect:
		if err = system.UpdateSitePlayList(s.Id, list); err != nil {
			log.Println("SaveDetails Error: ", err)
		}
	}
}

//func HandleCollect(id string, h int) error {
//	s := system.FindCollectSourceById(id)
//	if s == nil {
//		log.Println("Cannot Find Collect Source Site")
//		return errors.New(" Cannot Find Collect Source Site ")
//	} else if !s.State {
//		log.Println(" The acquisition site was disabled ")
//		return errors.New(" The acquisition site was disabled ")
//	}
//	if s.Grade == system.MasterCollect && s.State {
//		if !system.ExistsCategoryTree() {
//			CollectCategory(s)
//		}
//	}
//	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
//	switch {
//	case h < 0:
//		if s.Grade == system.MasterCollect {
//			system.FilmZero()
//		} else {
//			system.ResetSlaveMovieInfoTable()
//		}
//	case h > 0:
//		r.Params.Set("h", fmt.Sprint(h))
//	default:
//		log.Println("Params Collect time Exception !!!")
//		return errors.New(" Params Collect time Exception !!! ")
//	}
//	pageCount, err := spiderCore.GetPageCount(r)
//	if err != nil {
//		pageCount, err = spiderCore.GetPageCount(r)
//		if err != nil {
//			return err
//		}
//	}
//	switch s.CollectType {
//	case system.CollectVideo:
//		if s.Interval > 500 {
//			for i := 1; i <= pageCount; i++ {
//				collectFilm(s, h, i)
//				time.Sleep(time.Duration(s.Interval) * time.Millisecond)
//			}
//		} else if pageCount <= config.MAXGoroutine*2 {
//			for i := 1; i <= pageCount; i++ {
//				collectFilm(s, h, i)
//			}
//		} else {
//			ConcurrentPageSpider(pageCount, s, h, collectFilm)
//		}
//		if s.Grade == system.MasterCollect {
//			if h < 0 {
//				system.SyncMovieDetail(s.Id, s.Grade)
//				system.AddSearchIndex()
//			}
//			if s.SyncPictures {
//				system.SyncFilmPicture()
//			}
//			ClearCache()
//		} else if s.Grade == system.SlaveCollect {
//			if h < 0 {
//				system.SyncMovieDetail(s.Id, s.Grade)
//			}
//		}
//
//	case system.CollectArticle, system.CollectActor, system.CollectRole, system.CollectWebSite:
//		log.Println("Chức năng thu thập này chưa mở!!!")
//		return errors.New("Chức năng thu thập này chưa mở")
//	}
//	log.Println("Spider Task Exercise Success")
//	return nil
//}
//func collectFilm(s *system.FilmSource, h, pg int) {
//	r := util.RequestInfo{Uri: s.Uri, Params: url.Values{}}
//	r.Params.Set("pg", fmt.Sprint(pg))
//	if h > 0 {
//		r.Params.Set("h", fmt.Sprint(h))
//	}
//	list, err := spiderCore.GetFilmDetail(r)
//	if err != nil || len(list) <= 0 {
//		fr := system.FailureRecord{OriginId: s.Id, OriginName: s.Name, Uri: s.Uri, CollectType: system.CollectVideo, PageNumber: pg, Hour: h, Cause: fmt.Sprintln(err), Status: 1}
//		system.SaveFailureRecord(fr)
//		log.Println("GetMovieDetail Error: ", err)
//		return
//	}
//	switch s.Grade {
//	case system.MasterCollect:
//		if err = system.MovieDetailCache(list); err != nil {
//			log.Println("SaveDetails Error: ", err)
//		}
//		//break
//		//if h > 0 && h < config.FilmSaveCacheThreshold {
//		//	if err = system.BatchUpdateDetails(list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//} else {
//		//	if err = system.MovieDetailCache(list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//}
//		if s.SyncPictures {
//			if err = system.SaveVirtualPic(conver.ConvertVirtualPicture(list)); err != nil {
//				log.Println("SaveVirtualPic Error: ", err)
//			}
//		}
//	case system.SlaveCollect:
//		if err = system.SlaveDetailCache(s.Id, list); err != nil {
//			log.Println("SaveDetails Error: ", err)
//		}
//		//if h > 0 && h < config.FilmSaveCacheThreshold {
//		//	if err = system.UpdateSitePlayList(s.Id, list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//} else {
//		//	if err = system.SlaveDetailCache(s.Id, list); err != nil {
//		//		log.Println("SaveDetails Error: ", err)
//		//	}
//		//}
//	}
//}
//
//func ConcurrentPageSpider(capacity int, s *system.FilmSource, h int, collectFunc func(s *system.FilmSource, hour, pageNumber int)) {
//	ch := make(chan int, capacity)
//	waitCh := make(chan int)
//	for i := 1; i <= capacity; i++ {
//		ch <- i
//	}
//	close(ch)
//	var GoroutineNum = config.MAXGoroutine
//	if capacity < GoroutineNum {
//		GoroutineNum = capacity
//	}
//	for i := 0; i < GoroutineNum; i++ {
//		go func() {
//			defer func() { waitCh <- 0 }()
//			for {
//				pg, ok := <-ch
//				if !ok {
//					break
//				}
//				collectFunc(s, h, pg)
//			}
//		}()
//	}
//	for i := 0; i < GoroutineNum; i++ {
//		<-waitCh
//	}
//}


func SingleRecoverSpider(fr *system.FailureRecord) {
	source := system.FindCollectSourceById(fr.OriginId)
	if source == nil || !source.State {
		return
	}
	h := fr.Hour
	switch {
	case h > 2 && h < 360:
		h := h + int(math.Ceil(time.Since(fr.CreatedAt).Hours()))
		if err := HandleCollectRefine(source.Id, h); err == nil {
			system.ChangeRecord(fr, 0)
		}
	case h < 0, h > 4320:
		s := source
		params, err := url.ParseQuery(fr.Params)
		if err != nil {
			log.Println("SingleRecoverSpider Error: ", err)
			return
		}
		r := util.RequestInfo{Uri: s.Uri, Params: params}
		if err := collectFilmRefine(s, r); err == nil {
			system.ChangeRecord(fr, 0)
		}
	default:
		break
	}
}

func FullRecoverSpider() {
	list := system.PendingRecord()

	for _, fr := range list {
		source := system.FindCollectSourceById(fr.OriginId)
		if source == nil || !source.State {
			continue
		}
		h := fr.Hour + int(math.Ceil(time.Since(fr.CreatedAt).Hours()))
		switch {
		case fr.Hour > 0 && fr.Hour < 4320:
			if err := HandleCollectRefine(source.Id, h); err == nil {
				system.ChangeRecord(&fr, 0)
			}
		case fr.Hour < 0, fr.Hour > 4320:
			s := source
			params, err := url.ParseQuery(fr.Params)
			if err != nil {
				log.Println("SingleRecoverSpider Error: ", err)
				break
			}
			r := util.RequestInfo{Uri: s.Uri, Params: params}
			if h > 0 {
				r.Params.Set("h", strconv.Itoa(h))
			}
			if err := collectFilmRefine(s, r); err == nil {
				system.ChangeRecord(&fr, 0)
			}
		default:
			break
		}
	}

}

func FullSyncMovieDetail() {
	log.Println("FullSyncMovieDetail: collect data is written directly to database, nothing to sync")
}


func CollectApiTest(s system.FilmSource) error {
	return testCollector(s)
}
