package v1alpha1

import (
	"context"
	"fmt"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
)

func (s Handler) GetJob(ctx context.Context, req serverv1alpha1.GetJobRequestObject) (serverv1alpha1.GetJobResponseObject, error) {
	j, err := s.serverService.JobByID(ctx, req.ProjectId.String(), req.JobId.String())
	if err != nil {
		return nil, fmt.Errorf("job by id: %w", err)
	}

	return serverv1alpha1.GetJob200JSONResponse{
		Job: codec.JobToTransport(j),
	}, nil
}
