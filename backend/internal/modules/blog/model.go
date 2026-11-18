package blog

import (
	"time"

	"github.com/google/uuid"
)

type Post struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title           string     `gorm:"size:200;not null" json:"title"`
	Slug            string     `gorm:"size:220;uniqueIndex;not null" json:"slug"`
	Excerpt         string     `gorm:"type:text" json:"excerpt"`
	Content         string     `gorm:"type:text;not null" json:"content"`
	CoverImageURL   string     `gorm:"size:500" json:"cover_image_url"`
	AuthorName      string     `gorm:"size:120" json:"author_name"`
	Status          string     `gorm:"size:20;not null;default:'draft'" json:"status"`
	IsFeatured      bool       `gorm:"default:false" json:"is_featured"`
	MetaTitle       string     `gorm:"size:200" json:"meta_title"`
	MetaDescription string     `gorm:"size:300" json:"meta_description"`
	PublishedAt     *time.Time `json:"published_at"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (Post) TableName() string { return "blog_posts" }
