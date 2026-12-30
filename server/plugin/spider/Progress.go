package spider

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	ProgressRunning  = "running"
	ProgressStopping = "stopping"
	ProgressStopped  = "stopped"
	ProgressSuccess  = "success"
	ProgressPartial  = "partial"
	ProgressFailed   = "failed"
	progressKeep     = 30 * time.Minute
)

type CollectProgress struct {
	Id        string `json:"id"`
	TaskToken string `json:"taskToken"`
	Name      string `json:"name"`
	Hour      int    `json:"hour"`
	Status    string `json:"status"`
	Stage     string `json:"stage"`
	Total     int    `json:"total"`
	Done      int    `json:"done"`
	Failed    int    `json:"failed"`
	Skipped   int    `json:"skipped"`
	Message   string `json:"message"`
	StartAt   int64  `json:"startAt"`
	EndAt     int64  `json:"endAt"`
	ctx       context.Context
	cancel    context.CancelFunc
}

var progress = struct {
	sync.Mutex
	m map[string]*CollectProgress
}{m: map[string]*CollectProgress{}}

func activeStatus(status string) bool {
	return status == ProgressRunning || status == ProgressStopping
}

func IsCollecting(id string) bool {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	return p != nil && activeStatus(p.Status)
}

func startProgress(id, name string, h int) (*CollectProgress, error) {
	progress.Lock()
	defer progress.Unlock()
	if p := progress.m[id]; p != nil && activeStatus(p.Status) {
		return nil, errors.New("Nguồn này đã có tác vụ thu thập đang chạy hoặc đang dừng")
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &CollectProgress{Id: id, TaskToken: uuid.NewString(), Name: name, Hour: h,
		Status: ProgressRunning, Stage: "Đang chuẩn bị", StartAt: time.Now().Unix(), ctx: ctx, cancel: cancel}
	progress.m[id] = p
	copy := *p
	return &copy, nil
}

func StopCollect(id, token string) error {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	if token == "" || p == nil || p.TaskToken != token {
		return errors.New("Tác vụ thu thập đã thay đổi hoặc không tồn tại, vui lòng làm mới rồi thử lại")
	}
	if p.Status == ProgressStopping || p.Status == ProgressStopped {
		return nil
	}
	if p.Status != ProgressRunning {
		return errors.New("Tác vụ thu thập đã kết thúc")
	}
	p.Status, p.Stage = ProgressStopping, "Đang dừng"
	p.Message = "Đang chờ các yêu cầu và thao tác ghi đã bắt đầu hoàn tất, dữ liệu đã thu thập sẽ được giữ lại"
	p.cancel()
	return nil
}

func admitCollect(id, token string) bool {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	if token == "" {
		return p == nil || !activeStatus(p.Status)
	}
	return p != nil && p.TaskToken == token && p.Status == ProgressRunning
}

func updateProgress(id, token string, fn func(*CollectProgress)) {
	progress.Lock()
	defer progress.Unlock()
	if p := progress.m[id]; p != nil && token != "" && p.TaskToken == token && activeStatus(p.Status) {
		fn(p)
	}
}

func setStage(id, token, stage string) {
	updateProgress(id, token, func(p *CollectProgress) {
		if p.Status == ProgressRunning {
			p.Stage = stage
		}
	})
}

func addTotal(id, token string, n int) {
	updateProgress(id, token, func(p *CollectProgress) { p.Total += n })
}

func addSkipped(id, token string, n int) {
	if n > 0 {
		updateProgress(id, token, func(p *CollectProgress) { p.Skipped += n })
	}
}

func RemoveProgress(id string, tokens ...string) error {
	progress.Lock()
	defer progress.Unlock()
	p := progress.m[id]
	if p == nil {
		return nil
	}
	if len(tokens) > 0 && tokens[0] != "" && p.TaskToken != tokens[0] {
		return errors.New("Tác vụ thu thập đã thay đổi, vui lòng làm mới rồi thử lại")
	}
	if activeStatus(p.Status) {
		return errors.New("Tác vụ thu thập vẫn đang chạy hoặc đang dừng, không thể gỡ bỏ")
	}
	delete(progress.m, id)
	return nil
}

func pageDone(id, token string, err error) {
	updateProgress(id, token, func(p *CollectProgress) {
		if err != nil {
			p.Failed++
			if p.Status == ProgressRunning {
				p.Message = err.Error()
			}
		} else {
			p.Done++
		}
	})
}

func finishProgress(id, token string, err error) {
	updateProgress(id, token, func(p *CollectProgress) {
		p.cancel()
		p.EndAt, p.Stage = time.Now().Unix(), "Đã kết thúc"
		switch {
		case err != nil && !errors.Is(err, context.Canceled):
			p.Status, p.Message = ProgressFailed, err.Error()
		case p.Status == ProgressStopping || errors.Is(err, context.Canceled):
			p.Status, p.Stage = ProgressStopped, "Đã dừng"
			p.Message = "Lần thu thập này đã dừng, dữ liệu đã thu thập được giữ lại; nếu muốn thu thập lại, hãy tạo tác vụ mới"
		case p.Failed > 0 && p.Done == 0:
			p.Status = ProgressFailed
			p.Message = "Tất cả các trang đều thu thập thất bại, lỗi gần nhất: " + p.Message
		case p.Failed > 0:
			p.Status = ProgressPartial
			p.Message = "Một số trang thu thập thất bại, có thể thử lại trong «Bản ghi thất bại», lỗi gần nhất: " + p.Message
		default:
			p.Status, p.Message = ProgressSuccess, "Thu thập hoàn tất"
		}
	})
}

func GetProgressList() []CollectProgress {
	progress.Lock()
	defer progress.Unlock()
	now := time.Now()
	list := make([]CollectProgress, 0, len(progress.m))
	for id, p := range progress.m {
		if p.EndAt > 0 && now.Sub(time.Unix(p.EndAt, 0)) > progressKeep {
			delete(progress.m, id)
			continue
		}
		list = append(list, *p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].StartAt > list[j].StartAt })
	return list
}
