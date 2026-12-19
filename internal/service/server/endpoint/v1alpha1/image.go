package v1alpha1

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	apierr "github.com/spacechunks/control-plane/internal/error"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
	"github.com/spacechunks/control-plane/internal/service/server/image"
)

func (s Handler) ListImages(ctx context.Context, req serverv1alpha1.ListImagesRequestObject) (serverv1alpha1.ListImagesResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (s Handler) CreateImage(ctx context.Context, req serverv1alpha1.CreateImageRequestObject) (serverv1alpha1.CreateImageResponseObject, error) {
	args := image.CreateImageArgs{
		Name:   req.Body.Name,
		Labels: req.Body.Labels,
	}

	img, err := s.imageService.CreateImage(ctx, args)
	if err != nil {
		return nil, err
	}

	return serverv1alpha1.CreateImage200JSONResponse{
		Image: codec.ImageToTransport(img),
	}, nil
}

func (s Handler) DeleteImage(ctx context.Context, req serverv1alpha1.DeleteImageRequestObject) (serverv1alpha1.DeleteImageResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (s Handler) GetImage(ctx context.Context, req serverv1alpha1.GetImageRequestObject) (serverv1alpha1.GetImageResponseObject, error) {
	img, err := s.imageService.ImageByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return serverv1alpha1.GetImage200JSONResponse{
		Image: codec.ImageToTransport(img),
	}, nil
}

func (s Handler) UploadImage(ctx context.Context, req serverv1alpha1.UploadImageRequestObject) (serverv1alpha1.UploadImageResponseObject, error) {
	img, err := s.imageService.ImageByID(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("by id: %w", err)
	}

	part, err := nextFilePart(req)
	if err != nil {
		return nil, err
	}

	defer part.Close()

	if err := s.imageService.SaveImage(ctx, img.ID, part); err != nil {
		if m, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, apierr.BadRequest(
				fmt.Sprintf("upload size exceeded. uploads can only be %d bytes at max", m.Limit),
			)
		}
		return nil, fmt.Errorf("save: %w", err)
	}

	return serverv1alpha1.UploadImage201Response{}, nil
}

func nextFilePart(req serverv1alpha1.UploadImageRequestObject) (*multipart.Part, error) {
	for {
		part, err := req.Body.NextPart()
		if err == io.EOF {
			return nil, image.ErrFileFieldMissing
		}

		if err != nil {
			return nil, fmt.Errorf("next part: %w", err)
		}

		if part.FormName() != "file" || part.FileName() == "" {
			part.Close()
			continue
		}

		return part, nil
	}
}
