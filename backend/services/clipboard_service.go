package services

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ClipBoardService struct {
	app      *application.App
	storage  *StorageService
	ctx      context.Context
	cancel   context.CancelFunc
	mtx      sync.Mutex
	isPaused bool
	lastText string
}

func (s *ClipBoardService) SetApp(app *application.App) {
	s.app = app
}

func NewClipBoardService(storage *StorageService) *ClipBoardService {
	return &ClipBoardService{
		storage: storage,
	}
}

func (s *ClipBoardService) ServiceStartup(ctx context.Context, app application.ServiceOptions) error {
	// s.app = application.Get()
	s.ctx, s.cancel = context.WithCancel(ctx)

	if text, ok := s.app.Clipboard.Text(); ok {
		s.lastText = strings.TrimSpace(text)
	}

	go s.watchLoop()

	return nil
}

func (s *ClipBoardService) ServiceShutdown() error {
	if s.cancel != nil {
		s.cancel()
	}

	return nil
}

func (s *ClipBoardService) CopyToClipboard(text string) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	s.lastText = text

	if !s.app.Clipboard.SetText(text) {
		return errors.New("не удалось записать текст в буфер обмена")
	}

	return nil
}

func (s *ClipBoardService) TogglePause() bool {
	s.mtx.Lock()
	s.isPaused = !s.isPaused
	paused := s.isPaused

	if !paused {
		if text, ok := s.app.Clipboard.Text(); ok {
			s.lastText = strings.TrimSpace(text)
		}
	}
	s.mtx.Unlock()

	s.app.Event.Emit("clipboard:pause_changed", paused)

	return paused
}

func (s *ClipBoardService) IsPaused() bool {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	return s.isPaused
}

func (s *ClipBoardService) watchLoop() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {

		case <-ticker.C:
			s.mtx.Lock()
			if s.isPaused {
				s.mtx.Unlock()
				continue
			}
			s.mtx.Unlock()

			text, ok := s.app.Clipboard.Text()
			trimmed := strings.TrimSpace(text)
			if !ok || trimmed == "" {
				continue
			}

			s.mtx.Lock()
			if trimmed == s.lastText {
				s.mtx.Unlock()
				continue
			}

			s.lastText = trimmed
			s.mtx.Unlock()

			s.storage.addItem(trimmed)

		case <-s.ctx.Done():
			return
		}
	}
}
