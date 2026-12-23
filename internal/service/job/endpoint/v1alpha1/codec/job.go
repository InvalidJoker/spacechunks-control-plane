package codec

import (
	jobv1alpha1 "github.com/spacechunks/control-plane/api/job/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/job/job"
)

func JobToTransport(j job.Job) jobv1alpha1.Job {
	ret := jobv1alpha1.Job{
		Id:         j.ID,
		ResourceId: j.ResourceID,
		State:      jobv1alpha1.JobState(j.State),
	}

	if j.Error != nil {
		ret.Error = &jobv1alpha1.Error{
			Type:    j.Error.Type,
			Message: j.Error.Message,
		}
	}

	return ret
}
