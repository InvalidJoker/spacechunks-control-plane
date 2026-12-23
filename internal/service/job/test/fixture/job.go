package fixture

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/job/job"
)

func Job(mod ...func(j *job.Job)) job.Job {
	j := job.Job{
		ID:         "019ad0c4-5b1e-7c3a-9f2d-4e8b6a1c0d27",
		ProjectID:  "019ad0c4-8f3a-7b21-a6e4-2c9d5e7f1b38",
		ResourceID: "019ad0c4-1d2e-7f4b-8a5c-6b7d8e9f0a1b",
		State:      job.JobStatePending,
		CreatedAt:  time.Date(2025, 2, 23, 13, 12, 15, 0, time.UTC),
		UpdatedAt:  time.Date(2025, 2, 23, 13, 12, 15, 0, time.UTC),
	}

	for _, fn := range mod {
		fn(&j)
	}

	return j
}
