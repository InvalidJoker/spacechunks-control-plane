package codec

import (
	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/image"
)

func ImageToTransport(i image.Image) serverv1alpha1.Image {
	return serverv1alpha1.Image{
		Id:        i.ID,
		Labels:    i.Labels,
		Name:      i.Name,
		CreatedAt: i.CreatedAt.String(),
		UpdatedAt: i.UpdatedAt.String(),
	}
}
