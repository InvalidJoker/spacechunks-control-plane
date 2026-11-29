package codec

import (
	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func JobToTransport(j server.Job) serverv1alpha1.Job {
	ret := serverv1alpha1.Job{
		Id:         j.ID,
		ResourceId: j.ResourceID,
		State:      serverv1alpha1.JobState(j.State),
	}

	if j.Error != nil {
		ret.Error = &serverv1alpha1.Error{
			Type:    j.Error.Type,
			Message: j.Error.Message,
		}
	}

	return ret
}
