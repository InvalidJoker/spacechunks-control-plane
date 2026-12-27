package v1alpha1

import (
	"context"
	"fmt"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/ptr"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func (s Handler) ListMinigameServers(ctx context.Context, req serverv1alpha1.ListMinigameServersRequestObject) (serverv1alpha1.ListMinigameServersResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (s Handler) CreateMinigameServer(
	ctx context.Context,
	req serverv1alpha1.CreateMinigameServerRequestObject,
) (serverv1alpha1.CreateMinigameServerResponseObject, error) {
	args := server.CreateMinigameServerArgs{
		ProjectID: req.ProjectId.String(),
		Name:      req.Body.Name,
		Labels:    ptr.Deref(req.Body.Labels),
		Image:     req.Body.FlavorId,
	}

	_, j, err := s.serverService.CreateMinigameServer(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("minigame server: %w", err)
	}

	return serverv1alpha1.CreateMinigameServer202JSONResponse{
		Job: codec.JobToTransport(j),
	}, nil
}

func (s Handler) DeleteMinigameServer(ctx context.Context, req serverv1alpha1.DeleteMinigameServerRequestObject) (serverv1alpha1.DeleteMinigameServerResponseObject, error) {
	_, j, err := s.serverService.DeleteMinigameServer(ctx, server.DeleteMinigameServerArgs{
		ProjectID: req.ProjectId.String(),
		ID:        req.Id,
	})
	if err != nil {
		return nil, fmt.Errorf("minigame server: %w", err)
	}

	return serverv1alpha1.DeleteMinigameServer202JSONResponse{
		Job: codec.JobToTransport(*j),
	}, nil
}

func (s Handler) GetMinigameServer(ctx context.Context, req serverv1alpha1.GetMinigameServerRequestObject) (serverv1alpha1.GetMinigameServerResponseObject, error) {
	serv, err := s.serverService.MinigameServerByID(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("by id: %w", err)
	}

	return serverv1alpha1.GetMinigameServer200JSONResponse{
		MinigameServer: codec.MinigameServerToTransport(serv),
	}, nil
}
