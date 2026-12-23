package v1alpha1

import (
	"context"
	"fmt"

	jobv1alpha1 "github.com/spacechunks/control-plane/api/job/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/job/endpoint/v1alpha1/codec"
)

func (h Handler) GetJob(ctx context.Context, req jobv1alpha1.GetJobRequestObject) (jobv1alpha1.GetJobResponseObject, error) {
	j, err := h.jobService.JobByID(ctx, req.ProjectId.String(), req.JobId.String())
	if err != nil {
		return nil, fmt.Errorf("job by id: %w", err)
	}

	return jobv1alpha1.GetJob200JSONResponse{
		Job: codec.JobToTransport(j),
	}, nil
}
