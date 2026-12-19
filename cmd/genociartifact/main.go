package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/klauspost/compress/zstd"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/content/oci"
)

func main() {
	out := flag.String("out", "dev/testdata/test-image-20mb.tar.zst", "output path for the generated OCI layout tar.zst")
	size := flag.Int64("size", 20<<20, "size in bytes of the random layer content")
	tag := flag.String("tag", "test-image:20mb-zstd", "tag to assign to the manifest inside the layout")
	// must match the imageArtifactType constant the control plane's upload
	// handler checks for (internal/service/server/image/upload.go).
	artifactType := flag.String("artifact-type", "application/vnd.chunks.cloud.image.v1", "artifactType set on the manifest")
	flag.Parse()

	if err := run(*out, *size, *tag, *artifactType); err != nil {
		log.Fatal(err)
	}
}

func run(out string, size int64, tag, artifactType string) error {
	ctx := context.Background()

	layerTar, err := buildLayerTar(size)
	if err != nil {
		return fmt.Errorf("build layer tar: %w", err)
	}

	layoutDir, err := os.MkdirTemp("", "oci-layout-*")
	if err != nil {
		return fmt.Errorf("mkdir temp: %w", err)
	}
	defer os.RemoveAll(layoutDir)

	store, err := oci.New(layoutDir)
	if err != nil {
		return fmt.Errorf("new store: %w", err)
	}

	layerDesc := ocispec.Descriptor{
		MediaType: "application/vnd.oci.image.layer.v1.tar",
		Digest:    digest.FromBytes(layerTar),
		Size:      int64(len(layerTar)),
	}

	if err := store.Push(ctx, layerDesc, bytes.NewReader(layerTar)); err != nil {
		return fmt.Errorf("push layer: %w", err)
	}

	manifestDesc, err := oras.PackManifest(ctx, store, oras.PackManifestVersion1_1, artifactType, oras.PackManifestOptions{
		Layers: []ocispec.Descriptor{layerDesc},
	})
	if err != nil {
		return fmt.Errorf("pack manifest: %w", err)
	}

	if err := store.Tag(ctx, manifestDesc, tag); err != nil {
		return fmt.Errorf("tag manifest: %w", err)
	}

	layoutTar, err := tarDir(layoutDir, size)
	if err != nil {
		return fmt.Errorf("tar layout: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("mkdir out dir: %w", err)
	}

	n, err := writeZstd(out, layoutTar)
	if err != nil {
		return fmt.Errorf("write zstd: %w", err)
	}

	fmt.Printf(
		"wrote %s: %d bytes zstd (layout tar %d bytes, layer %d bytes raw), tag %q\n",
		out, n, len(layoutTar), size, tag,
	)
	return nil
}

// buildLayerTar wraps size bytes of random (incompressible) content in a tar
// archive, so the layout tar's size is dominated by this layer.
func buildLayerTar(size int64) ([]byte, error) {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		return nil, fmt.Errorf("read random data: %w", err)
	}

	var buf bytes.Buffer
	buf.Grow(int(size) + 512)
	tw := tar.NewWriter(&buf)

	if err := tw.WriteHeader(&tar.Header{
		Name: "data.bin",
		Mode: 0o644,
		Size: size,
	}); err != nil {
		return nil, err
	}
	if _, err := tw.Write(data); err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// tarDir archives the contents of root (an OCI image layout directory) into
// a tar. oci-layout and index.json are written first, before any blobs/
// entry, since the control plane's streaming upload handler reads them to
// identify the layout's manifest among the blobs as it streams the archive,
// and so needs to see them before it gets there.
func tarDir(root string, sizeHint int64) ([]byte, error) {
	var buf bytes.Buffer
	buf.Grow(int(sizeHint) + 4096)
	tw := tar.NewWriter(&buf)

	for _, name := range []string{"oci-layout", "index.json"} {
		if err := tarFile(tw, root, name); err != nil {
			return nil, fmt.Errorf("tar %s: %w", name, err)
		}
	}

	blobsRoot := filepath.Join(root, "blobs")
	err := filepath.Walk(blobsRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = rel

		if info.IsDir() {
			hdr.Name += "/"
			return tw.WriteHeader(hdr)
		}

		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}

		sf, err := os.Open(path)
		if err != nil {
			return err
		}
		defer sf.Close()

		_, err = io.Copy(tw, sf)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// tarFile writes the single file root/name into tw as name.
func tarFile(tw *tar.Writer, root, name string) error {
	path := filepath.Join(root, name)

	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	hdr, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}
	hdr.Name = name

	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(tw, f)
	return err
}

// writeZstd zstd-compresses data and writes it to out, returning the
// compressed size.
func writeZstd(out string, data []byte) (int64, error) {
	f, err := os.Create(out)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	enc, err := zstd.NewWriter(f)
	if err != nil {
		return 0, err
	}

	if _, err := enc.Write(data); err != nil {
		enc.Close()
		return 0, err
	}
	if err := enc.Close(); err != nil {
		return 0, err
	}

	fi, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}
