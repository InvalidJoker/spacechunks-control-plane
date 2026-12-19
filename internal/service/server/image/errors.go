package image

import (
	"fmt"

	apierr "github.com/spacechunks/control-plane/internal/error"
)

var (
	ErrImageNotFound      = apierr.NotFound("image not found")
	ErrInvalidImageType   = apierr.BadRequest("invalid image type")
	ErrTooManyTags        = apierr.BadRequest("oci artifact should contain only one tag")
	ErrImageAlreadyExists = apierr.Conflict("image already uploaded")
	ErrArchiveTooLarge    = apierr.BadRequest(
		fmt.Sprintf("decompressed archive larger than %d bytes", int64(maxUncompressed)),
	)
	ErrInvalidImage      = apierr.BadRequest(fmt.Sprintf("invalid oci layout: missing index.json"))
	ErrFileFieldMissing  = apierr.BadRequest(fmt.Sprintf("file field missing"))
	ErrNotZSTDCompressed = apierr.BadRequest("file is not zstd compressed")
)
