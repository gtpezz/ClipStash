package services

import (
	"changeme/backend/models"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type StorageService struct {
	app      *application.App
	mtx      sync.RWMutex
	items    []models.ClipItem
	filePath string
	MaxItems uint
}

func (s *StorageService) SetApp(app *application.App) {
	s.app = app
}

func NewStorageService(maxItems uint) *StorageService {
	return &StorageService{
		MaxItems: maxItems,
	}
}

func (s *StorageService) ServiceStartup(ctx context.Context, app application.ServiceOptions) error {
	// s.app = application.Get()

	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	s.filePath = filepath.Join(dir, "ClipStashData", "clipboard.json")
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o700); err != nil {
		return err
	}

	s.mtx.Lock()
	defer s.mtx.Unlock()

	data, err := os.ReadFile(s.filePath)

	switch {
	case err == nil:
		if err := json.Unmarshal(data, &s.items); err != nil {
			s.items = nil
		}

	case errors.Is(err, fs.ErrNotExist):
		s.items = []models.ClipItem{}

	default:
		return err
	}

	return nil
}

func (s *StorageService) ServiceShutdown() error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	if s.filePath == "" {
		return nil
	}

	return s.save()
}

func (s *StorageService) save() error {
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(s.filePath, data, 0o600); err != nil {
		return err
	}

	return nil
}

func (s *StorageService) GetHistory(searchQuery string) []models.ClipItem {
	query := strings.ToLower(strings.TrimSpace(searchQuery))

	var result []models.ClipItem

	s.mtx.RLock()
	if query == "" {
		result = make([]models.ClipItem, len(s.items))
		copy(result, s.items)
	} else {
		result = make([]models.ClipItem, 0)
		for _, v := range s.items {
			if strings.Contains(strings.ToLower(v.Text), query) {
				result = append(result, v)
			}
		}
	}
	s.mtx.RUnlock()

	slices.SortFunc(result, func(a, b models.ClipItem) int {
		if a.IsPinned != b.IsPinned {
			if a.IsPinned {
				return -1
			}
			return 1
		}

		return b.CreatedAt.Compare(a.CreatedAt)
	})

	return result
}

func (s *StorageService) TogglePin(id string) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	for idx := range s.items {
		if s.items[idx].ID == id {
			s.items[idx].IsPinned = !s.items[idx].IsPinned
			return
		}
	}
}

func (s *StorageService) DeleteItem(id string) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	s.items = slices.DeleteFunc(s.items, func(item models.ClipItem) bool {
		return item.ID == id
	})
}

func (s *StorageService) ClearUnpinned() error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	s.items = slices.DeleteFunc(s.items, func(item models.ClipItem) bool {
		return item.IsPinned == false
	})

	return nil
}

func (s *StorageService) addItem(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}

	wasPinned := false

	s.mtx.Lock()
	defer s.mtx.Unlock()

	for i, v := range s.items {
		if v.Text == text {
			wasPinned = v.IsPinned
			s.items = append(s.items[:i], s.items[i+1:]...)
			break
		}
	}

	item := models.ClipItem{
		ID:        strconv.FormatInt(time.Now().UnixNano(), 10),
		Text:      text,
		IsPinned:  wasPinned,
		CreatedAt: time.Now().UTC(),
	}

	s.items = append([]models.ClipItem{item}, s.items...)

	unpinnedCount := 0
	for _, v := range s.items {
		if !v.IsPinned {
			unpinnedCount++
		}
	}

	if unpinnedCount > int(s.MaxItems) {
		for i, v := range slices.Backward(s.items) {
			if !v.IsPinned {
				s.items = append(s.items[:i], s.items[i+1:]...)
				break
			}
		}
	}

	if s.app != nil {
		s.app.Event.Emit("clipboard:new_item", item)
	}
}
