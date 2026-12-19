package image

import "time"

type Image struct {
	ID         string
	Name       string
	Labels     map[string]string
	UploadedAt *time.Time
	PushedAt   *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
