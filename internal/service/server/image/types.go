package image

import "time"

type Image struct {
	ID        string
	Name      string
	Labels    map[string]string
	Uploaded  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
