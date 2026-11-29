package server

import apierr "github.com/spacechunks/control-plane/internal/error"

var (
	ErrServerNotFound = apierr.NotFound("server not found")
	ErrJobNotFound    = apierr.NotFound("job not found")
)
