package models

import "time"

type ClipItem struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	IsPinned  bool      `json:"is_pinned"`
	CreatedAt time.Time `json:"created_at"`
}
