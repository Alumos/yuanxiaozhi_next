package pingjia

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"sync"

	"yxz/internal/core"
)

type scores [4]int

type Module struct {
	app   *core.App
	write sync.Mutex
	mu    sync.RWMutex
	votes map[int]scores
}

func New(app *core.App) *Module       { return &Module{app: app, votes: make(map[int]scores)} }
func (m *Module) Name() string        { return "pingjia" }
func (m *Module) Check(fs.FS) []error { return nil }
func (m *Module) Snapshot() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return json.Marshal(m.votes)
}
func (m *Module) Restore(data []byte) error {
	var votes map[int][]int
	if err := json.Unmarshal(data, &votes); err != nil {
		return err
	}
	for seat, stars := range votes {
		if valid(stars) {
			m.votes[seat] = scores(stars)
		}
	}
	return nil
}
func (m *Module) Reset() {
	m.write.Lock()
	defer m.write.Unlock()
	m.mu.Lock()
	clear(m.votes)
	m.mu.Unlock()
	m.app.Hub(m.Name()).Publish("all", "reset", true)
}
func valid(stars []int) bool {
	if len(stars) != 4 {
		return false
	}
	for _, star := range stars {
		if star < 1 || star > 5 {
			return false
		}
	}
	return true
}
func (m *Module) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/pingjia/mine", func(w http.ResponseWriter, r *http.Request) {
		seat := m.app.SeatOf(r)
		if seat == 0 {
			core.Err(w, 401, "请先选择座位", "no_seat")
			return
		}
		m.mu.RLock()
		stars, submitted := m.votes[seat]
		m.mu.RUnlock()
		core.JSON(w, map[string]any{"stars": stars, "submitted": submitted})
	})
	mux.HandleFunc("POST /api/pingjia/submit", func(w http.ResponseWriter, r *http.Request) {
		seat := m.app.SeatOf(r)
		if seat == 0 {
			core.Err(w, 401, "请先选择座位", "no_seat")
			return
		}
		var in struct{ Stars []int }
		if core.Body(r, &in) != nil || !valid(in.Stars) {
			core.Err(w, 400, "请为四项目标各选一至五星", "stars")
			return
		}
		m.write.Lock()
		defer m.write.Unlock()
		m.mu.Lock()
		m.votes[seat] = scores(in.Stars)
		m.mu.Unlock()
		m.app.SaveNow(m.Name())
		m.app.Hub(m.Name()).Publish("screen", "updated", true)
		core.JSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/pingjia/screen/state", m.app.Teacher(func(w http.ResponseWriter, r *http.Request) {
		var bins [4][5]int
		m.mu.RLock()
		count := len(m.votes)
		for _, vote := range m.votes {
			for index, star := range vote {
				bins[index][star-1]++
			}
		}
		m.mu.RUnlock()
		core.JSON(w, map[string]any{"count": count, "seats": len(m.app.Seats), "bins": bins})
	}))
}
