package v1alpha1

import (
	"context"
	"fmt"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	apierr "github.com/spacechunks/control-plane/internal/error"
	"github.com/spacechunks/control-plane/internal/ptr"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func (s Handler) ListServers(ctx context.Context, req serverv1alpha1.ListServersRequestObject) (serverv1alpha1.ListServersResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (s Handler) CreateServer(
	ctx context.Context,
	req serverv1alpha1.CreateServerRequestObject,
) (serverv1alpha1.CreateServerResponseObject, error) {
	if req.Body.Type == serverv1alpha1.Persistent || req.Body.Type == serverv1alpha1.Ephemeral {
		return nil, apierr.Unimplemented("persistent and ephemeral server types are not implemented")
	}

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

	return serverv1alpha1.CreateServer202JSONResponse{
		Job: serverv1alpha1.JobReference{Id: j.ID},
	}, nil
}

func (s Handler) DeleteServer(ctx context.Context, req serverv1alpha1.DeleteServerRequestObject) (serverv1alpha1.DeleteServerResponseObject, error) {
	_, j, err := s.serverService.DeleteMinigameServer(ctx, server.DeleteMinigameServerArgs{
		ProjectID: req.ProjectId.String(),
		ID:        req.Id,
	})
	if err != nil {
		return nil, fmt.Errorf("minigame server: %w", err)
	}

	return serverv1alpha1.DeleteServer202JSONResponse{
		Job: serverv1alpha1.JobReference{Id: j.ID},
	}, nil
}

func (s Handler) GetServer(ctx context.Context, req serverv1alpha1.GetServerRequestObject) (serverv1alpha1.GetServerResponseObject, error) {
	serv, err := s.serverService.ServerByID(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("by id: %w", err)
	}

	return serverv1alpha1.GetServer200JSONResponse{
		Server: codec.ServerToTransport(serv),
	}, nil

}

func (s Handler) UpdateServer(ctx context.Context, req serverv1alpha1.UpdateServerRequestObject) (serverv1alpha1.UpdateServerResponseObject, error) {
	//TODO implement me
	panic("implement me")
}
