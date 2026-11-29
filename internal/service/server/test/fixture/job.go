package fixture

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func Job(mod ...func(j *server.Job)) server.Job {
	j := server.Job{
		ID:         "019ad0c4-5b1e-7c3a-9f2d-4e8b6a1c0d27",
		ProjectID:  "019ad0c4-8f3a-7b21-a6e4-2c9d5e7f1b38",
		ResourceID: Server().ID,
		State:      server.JobStatePending,
		CreatedAt:  time.Date(2025, 2, 23, 13, 12, 15, 0, time.UTC),
		UpdatedAt:  time.Date(2025, 2, 23, 13, 12, 15, 0, time.UTC),
	}

	for _, fn := range mod {
		fn(&j)
	}

	return j
}
