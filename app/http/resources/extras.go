package resources

import (
	"time"

	"goravel/app/models"
)

type DictionaryItemResource struct {
	ID           uint   `json:"id"`
	DictionaryID uint   `json:"dictionary_id"`
	Label        string `json:"label"`
	Value        string `json:"value"`
	BadgeColor   string `json:"badge_color"`
	Sort         int    `json:"sort"`
	IsActive     bool   `json:"is_active"`
}

type DictionaryResource struct {
	ID          uint                     `json:"id"`
	Name        string                   `json:"name"`
	Code        string                   `json:"code"`
	Description string                   `json:"description"`
	Items       []DictionaryItemResource `json:"items"`
}

func NewDictionaryResource(d models.Dictionary) DictionaryResource {
	items := make([]DictionaryItemResource, 0, len(d.Items))
	for _, it := range d.Items {
		items = append(items, DictionaryItemResource{
			ID:           it.ID,
			DictionaryID: it.DictionaryID,
			Label:        it.Label,
			Value:        it.Value,
			BadgeColor:   it.BadgeColor,
			Sort:         it.Sort,
			IsActive:     it.IsActive,
		})
	}
	return DictionaryResource{
		ID:          d.ID,
		Name:        d.Name,
		Code:        d.Code,
		Description: d.Description,
		Items:       items,
	}
}

type AnnouncementResource struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Level       string     `json:"level"`
	IsPublished bool       `json:"is_published"`
	PublishedAt *time.Time `json:"published_at"`
	AuthorName  string     `json:"author_name"`
	IsRead      bool       `json:"is_read"`
	CreatedAt   time.Time  `json:"created_at"`
}

func NewAnnouncementResource(a models.Announcement, isRead bool) AnnouncementResource {
	author := ""
	if a.User != nil {
		author = a.User.Name
	}
	return AnnouncementResource{
		ID:          a.ID,
		Title:       a.Title,
		Content:     a.Content,
		Level:       a.Level,
		IsPublished: a.IsPublished,
		PublishedAt: a.PublishedAt,
		AuthorName:  author,
		IsRead:      isRead,
		CreatedAt:   a.CreatedAt,
	}
}

type LoginLogResource struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Email     string    `json:"email"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	Success   bool      `json:"success"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func NewLoginLogResource(l models.LoginLog) LoginLogResource {
	return LoginLogResource{
		ID:        l.ID,
		UserID:    l.UserID,
		Email:     l.Email,
		IP:        l.IP,
		UserAgent: l.UserAgent,
		Success:   l.Success,
		Reason:    l.Reason,
		CreatedAt: l.CreatedAt,
	}
}
