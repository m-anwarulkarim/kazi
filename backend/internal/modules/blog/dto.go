package blog

type CreatePostRequest struct {
	Title           string `json:"title" validate:"required"`
	Slug            string `json:"slug,omitempty"`
	Excerpt         string `json:"excerpt,omitempty"`
	Content         string `json:"content" validate:"required"`
	CoverImageURL   string `json:"cover_image_url,omitempty"`
	AuthorName      string `json:"author_name,omitempty"`
	Status          string `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
	IsFeatured      bool   `json:"is_featured,omitempty"`
	MetaTitle       string `json:"meta_title,omitempty"`
	MetaDescription string `json:"meta_description,omitempty"`
}

type UpdatePostRequest struct {
	Title           *string `json:"title,omitempty"`
	Slug            *string `json:"slug,omitempty"`
	Excerpt         *string `json:"excerpt,omitempty"`
	Content         *string `json:"content,omitempty"`
	CoverImageURL   *string `json:"cover_image_url,omitempty"`
	AuthorName      *string `json:"author_name,omitempty"`
	Status          *string `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
	IsFeatured      *bool   `json:"is_featured,omitempty"`
	MetaTitle       *string `json:"meta_title,omitempty"`
	MetaDescription *string `json:"meta_description,omitempty"`
}

type PublicPostListResponse struct {
	Posts []Post `json:"posts"`
	Total int64  `json:"total"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}
