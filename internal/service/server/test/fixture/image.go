package fixture

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/server/image"
)

func Image(mod ...func(c *image.Image)) image.Image {
	c := image.Image{
		ID:        "22bf2929-8e34-4d52-baea-ee15290220d9",
		Name:      "test-img",
		Labels:    map[string]string{"k": "v"},
		Uploaded:  false,
		CreatedAt: time.Date(2026, 2, 28, 10, 26, 0, 0, time.UTC),
		UpdatedAt: time.Date(2027, 2, 28, 10, 26, 0, 0, time.UTC),
	}

	for _, fn := range mod {
		fn(&c)
	}

	return c
}
