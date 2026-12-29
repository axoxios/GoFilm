package spider

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// 进度和停止信号仅保存在内存中，服务重启后清空，不提供断点恢复。
const (
	ProgressRunning  = "running"
	ProgressStopping = "stopping"
	ProgressStopped  = "stopped"
	ProgressSuccess  = "success"
	ProgressPartial  = "partial"
	ProgressFailed   = "failed"
	progressKeep     = 30 * time.Minute
)

// CollectProgress 单个采集站的一次任务实例。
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

// startProgress 在返回启动成功前原子占用站点，避免立即停止或重复启动的竞态。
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
	// 返回副本，执行线程不直接读取锁保护下的可变状态。
	copy := *p
	return &copy, nil
}

// StopCollect 只停止指定任务实例；信号发出后，已准入的页面仍完整收尾。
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

// admitCollect 与停止操作共用锁：停止之后不再准入新页面。
// 无任务标识的按 ID 更新及单页重试不允许穿过同站正在运行的常规任务。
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

// finishProgress 仅在该实例的执行线程及所有 worker 退出后调用。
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
