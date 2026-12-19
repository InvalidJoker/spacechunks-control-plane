package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/klauspost/compress/zstd"
	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/content/oci"
	"github.com/oras-project/oras-go/v3/registry"
	"github.com/oras-project/oras-go/v3/registry/remote"
	"github.com/oras-project/oras-go/v3/registry/remote/errcode"
	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/job"
)

type PushImageWorker struct {
	river.WorkerDefaults[job.PushImage]
	logger   *slog.Logger
	imgRepo  image.Repository
	s3Client *s3.Client
	s3Bucket string
	registry *remote.Registry
}

func NewPushImageWorker(
	logger *slog.Logger,
	imgRepo image.Repository,
	s3Client *s3.Client,
	s3Bucket string,
	registry *remote.Registry,
) *PushImageWorker {
	return &PushImageWorker{
		logger:   logger,
		imgRepo:  imgRepo,
		s3Client: s3Client,
		s3Bucket: s3Bucket,
		registry: registry,
	}
}

func (w PushImageWorker) Work(ctx context.Context, riverJob *river.Job[job.PushImage]) error {
	id := riverJob.Args.ImageID

	dst, err := w.registry.Repository(ctx, "images/"+id)
	if err != nil {
		return fmt.Errorf("repository: %w", err)
	}

	pushed, err := hasTags(ctx, dst)
	if err != nil {
		return fmt.Errorf("check existing tags: %w", err)
	}

	if !pushed {
		w.logger.InfoContext(ctx, "pushing image", "image_id", id)

		if err := w.push(ctx, id, dst); err != nil {
			return fmt.Errorf("push: %w", err)
		}

		w.logger.InfoContext(ctx, "image pushed", "image_id", id)
	}

	if _, err := w.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(w.s3Bucket),
		Key:    aws.String("images/" + id),
	}); err != nil && !isNotFound(err) {
		return fmt.Errorf("delete object: %w", err)
	}

	now := time.Now()
	if _, err := w.imgRepo.UpdateImage(ctx, image.UpdateImageArgs{
		ID:        id,
		PushedAt:  &now,
		UpdatedAt: now,
	}, nil); err != nil {
		return fmt.Errorf("update image: %w", err)
	}

	return nil
}

func (w PushImageWorker) Timeout(*river.Job[job.PushImage]) time.Duration {
	return 5 * time.Minute // TODO: configurable
}

func (w PushImageWorker) push(ctx context.Context, id string, dst oras.Target) error {
	tmpDir, err := os.MkdirTemp("", "push-image-*")
	if err != nil {
		return fmt.Errorf("mkdir temp: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	var (
		archivePath = filepath.Join(tmpDir, "image.tar.zst")
		tarPath     = filepath.Join(tmpDir, "image.tar")
	)

	tm := transfermanager.New(w.s3Client)

	if _, err := tm.DownloadFile(ctx, &transfermanager.DownloadFileInput{
		Bucket:   aws.String(w.s3Bucket),
		Key:      aws.String("images/" + id),
		FilePath: archivePath,
	}); err != nil {
		return fmt.Errorf("download object: %w", err)
	}

	if err := decompress(archivePath, tarPath); err != nil {
		return fmt.Errorf("decompress: %w", err)
	}

	src, err := oci.NewFromTar(ctx, tarPath)
	if err != nil {
		return fmt.Errorf("open oci store: %w", err)
	}

	// the upload handler already guarantees the layout contains exactly one tagged manifest
	tags, err := registry.Tags(ctx, src)
	if err != nil {
		return fmt.Errorf("list tags: %w", err)
	}
	if len(tags) == 0 {
		return fmt.Errorf("no tag found in index.json")
	}
	tag := tags[0]

	if _, err := oras.Copy(ctx, src, tag, dst, "latest", oras.DefaultCopyOptions); err != nil {
		return fmt.Errorf("copy: %w", err)
	}

	return nil
}

func decompress(srcPath, dstPath string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer in.Close()

	dec, err := zstd.NewReader(in)
	if err != nil {
		return fmt.Errorf("zstd: %w", err)
	}
	defer dec.Close()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer out.Close()

	if _, err := dec.WriteTo(out); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}

func isNotFound(err error) bool {
	var respErr *smithyhttp.ResponseError
	return errors.As(err, &respErr) && respErr.HTTPStatusCode() == http.StatusNotFound
}

func hasTags(ctx context.Context, repo registry.TagLister) (bool, error) {
	tags, err := registry.Tags(ctx, repo)
	if err != nil {
		var errResp *errcode.ErrorResponse
		if errors.As(err, &errResp) && errResp.StatusCode == http.StatusNotFound {
			return false, nil
		}
		return false, err
	}

	return len(tags) > 0, nil
}
