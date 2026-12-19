package image

import (
	"archive/tar"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/klauspost/compress/zstd"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"golang.org/x/sync/errgroup"
)

const imageJobQueue = "image_v1"

const (
	// maxUncompressed guards the decompression step against zip bombs.
	// also stops people from uploading files larger than 1 GiB uncompressed.
	// TODO: make configurable at some point.
	maxUncompressed = 1 << 30 // 1 GiB

	imageArtifactType = "application/vnd.chunks.cloud.image.v1"
)

func (b Backend) SaveImage(ctx context.Context, id string, r io.Reader) error {
	key := objectKey(id)

	exists, err := b.objectExists(ctx, key)
	if err != nil {
		return fmt.Errorf("check existing object: %w", err)
	}

	if exists {
		return ErrImageAlreadyExists
	}

	pr, pw := io.Pipe()
	tee := io.TeeReader(r, pw)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		tm := transfermanager.New(b.s3Client)

		_, err := tm.UploadObject(gctx, &transfermanager.UploadObjectInput{
			Bucket: aws.String(b.s3Bucket),
			Key:    aws.String(key),
			Body:   tee,
		})
		if err != nil {
			// unblock the validator if it is still reading, so it does not
			// hang waiting for bytes that are never coming.
			pw.CloseWithError(err)
			return fmt.Errorf("upload: %w", err)
		}

		return pw.Close()
	})

	g.Go(func() error {
		defer pr.Close() // unblocks the uploader if we return early

		return validateArtifactType(ctx, b.logger, pr)
	})

	if err := g.Wait(); err != nil {
		if delErr := b.deleteObject(ctx, key); delErr != nil {
			b.logger.ErrorContext(ctx, "failed to clean up rejected image upload", "key", key, "err", delErr)
		}

		return fmt.Errorf("wait: %w", err)
	}

	now := time.Now()
	if _, err := b.imgRepo.UpdateImage(ctx, UpdateImageArgs{
		ID:         id,
		UploadedAt: &now,
		UpdatedAt:  now,
	}, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: imageJobQueue,
		},
		Args: job.PushImage{
			ImageID: id,
		},
		Fn: b.q.InsertJobTX,
	}); err != nil {
		if delErr := b.deleteObject(ctx, key); delErr != nil {
			b.logger.ErrorContext(ctx, "failed to clean up rejected image upload", "key", key, "err", delErr)
		}

		return fmt.Errorf("update image: %w", err)
	}

	return nil
}

func objectKey(id string) string {
	return "images/" + id
}

func (b Backend) objectExists(ctx context.Context, key string) (bool, error) {
	_, err := b.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(b.s3Bucket),
		Key:    aws.String(key),
	})
	if err == nil {
		return true, nil
	}

	var respErr *smithyhttp.ResponseError
	if errors.As(err, &respErr) && respErr.HTTPStatusCode() == http.StatusNotFound {
		return false, nil
	}

	return false, err
}

func (b Backend) deleteObject(ctx context.Context, key string) error {
	_, err := b.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(b.s3Bucket),
		Key:    aws.String(key),
	})

	return err
}

// validateArtifactType reads r as a zstd-compressed tar of an OCI image
// layout and checks index.json's manifest descriptor for the expected
// artifact type. It keeps draining the archive after finding index.json
// (rather than returning immediately) so a concurrent upload reading the
// same underlying stream via a tee is not left blocked waiting for bytes
// this side stopped consuming.
func validateArtifactType(ctx context.Context, logger *slog.Logger, r io.Reader) error {
	dec, err := zstd.NewReader(r, zstd.WithDecoderMaxMemory(256<<20))
	if err != nil {
		return fmt.Errorf("zstd: %w", err)
	}

	defer dec.Close()

	tr := tar.NewReader(&limitedReader{r: dec, remaining: maxUncompressed})

	var found bool

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			if errors.Is(err, zstd.ErrMagicMismatch) {
				return ErrNotZSTDCompressed
			}
			return fmt.Errorf("tar next: %w", err)
		}

		if hdr.Name != "index.json" {
			continue
		}

		desc, err := singleManifestDescriptor(tr)
		if err != nil {
			return fmt.Errorf("manifest descriptor: %w", err)
		}

		if desc.ArtifactType != imageArtifactType {
			logger.ErrorContext(ctx, "invalid image artifact type", "type", desc.ArtifactType)
			return ErrInvalidImageType
		}

		found = true
	}

	if !found {
		return ErrInvalidImage
	}

	return nil
}

func singleManifestDescriptor(r io.Reader) (ocispec.Descriptor, error) {
	var idx ocispec.Index
	if err := json.NewDecoder(r).Decode(&idx); err != nil {
		return ocispec.Descriptor{}, fmt.Errorf("decode index.json: %w", err)
	}

	var tagged []ocispec.Descriptor
	for _, m := range idx.Manifests {
		if m.Annotations[ocispec.AnnotationRefName] != "" {
			tagged = append(tagged, m)
		}
	}

	if len(tagged) != 1 {
		return ocispec.Descriptor{}, ErrTooManyTags
	}

	return tagged[0], nil
}

// limitedReader is like io.LimitReader, but returns ErrArchiveTooLarge
// instead of a silent io.EOF once the limit is reached, so callers can tell a
// truncated archive apart from one that exceeds the limit.
type limitedReader struct {
	r         io.Reader
	remaining int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.remaining <= 0 {
		return 0, ErrArchiveTooLarge
	}

	if int64(len(p)) > l.remaining {
		p = p[:l.remaining]
	}

	n, err := l.r.Read(p)
	l.remaining -= int64(n)

	return n, err
}
