package resources

import (
	"strings"
	"time"

	"goravel/app/models"
)

type MediaResource struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	UserName     string    `json:"user_name"`
	Disk         string    `json:"disk"`
	URL          string    `json:"url"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	IsImage      bool      `json:"is_image"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}

func NewMediaResource(m models.Media) MediaResource {
	userName := ""
	if m.User != nil {
		userName = m.User.Name
	}
	return MediaResource{
		ID:           m.ID,
		UserID:       m.UserID,
		UserName:     userName,
		Disk:         m.Disk,
		URL:          m.URL,
		OriginalName: m.OriginalName,
		MimeType:     m.MimeType,
		IsImage:      strings.HasPrefix(strings.ToLower(m.MimeType), "image/"),
		Size:         m.Size,
		CreatedAt:    m.CreatedAt,
	}
}
