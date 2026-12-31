package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/klauspost/compress/zstd"
)

// The layer media types a capture can read. Anything else -- an
// uncompressed tar, a foreign compression, an encrypted layer -- fails by
// name rather than being guessed at, because a layer the extractor cannot
// open would otherwise surface as "ace.jar not found".
const (
	ociLayerGzip    = "application/vnd.oci.image.layer.v1.tar+gzip"
	ociLayerZstd    = "application/vnd.oci.image.layer.v1.tar+zstd"
	dockerLayerGzip = "application/vnd.docker.image.rootfs.diff.tar.gzip"
)

var manifestAccept = strings.Join([]string{
	"application/vnd.oci.image.index.v1+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
	"application/vnd.oci.image.manifest.v1+json",
	"application/vnd.docker.distribution.manifest.v2+json",
}, ", ")

// aceJarMember is where the controller jar sits in a unifi-containers image.
const aceJarMember = "usr/lib/unifi/lib/ace.jar"

type imageRef struct {
	registry, repository, digest string
}

// parseImageRef accepts only a digest reference. A tag is a pointer that can
// move, and a capture has to name bytes that cannot.
func parseImageRef(ref string) (imageRef, error) {
	name, digest, ok := strings.Cut(ref, "@")
	if !ok || !strings.HasPrefix(digest, "sha256:") || len(digest) != len("sha256:")+64 {
		return imageRef{}, fmt.Errorf("image %q must be pinned by digest (name@sha256:<64 hex>)", ref)
	}
	registry, repository, ok := strings.Cut(name, "/")
	if !ok || !strings.Contains(registry, ".") || strings.Contains(repository, ":") {
		return imageRef{}, fmt.Errorf("image %q must be registry/repository@sha256:..., without a tag", ref)
	}
	return imageRef{registry: registry, repository: repository, digest: digest}, nil
}

type descriptor struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
	Platform  *struct {
		OS           string `json:"os"`
		Architecture string `json:"architecture"`
		Variant      string `json:"variant"`
	} `json:"platform"`
}

type manifestDoc struct {
	MediaType string       `json:"mediaType"`
	Config    descriptor   `json:"config"`
	Manifests []descriptor `json:"manifests"`
	Layers    []descriptor `json:"layers"`
}

// registryClient reads a public registry anonymously, with the bearer token
// the registry hands out for pull scope.
type registryClient struct {
	http  *http.Client
	ref   imageRef
	token string
}

func (r *registryClient) authenticate(ctx context.Context) error {
	tokenURL := fmt.Sprintf("https://%s/token?scope=%s", r.ref.registry,
		url.QueryEscape("repository:"+r.ref.repository+":pull"))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return err
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return fmt.Errorf("registry token: %w", withoutURL(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("registry token: HTTP %s", resp.Status)
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return fmt.Errorf("registry token: %w", err)
	}
	r.token = body.Token
	return nil
}

func (r *registryClient) get(ctx context.Context, kind, digest, accept string) (*http.Response, error) {
	u := fmt.Sprintf("https://%s/v2/%s/%s/%s", r.ref.registry, r.ref.repository, kind, digest)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", u, withoutURL(err))
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: HTTP %s", u, resp.Status)
	}
	return resp, nil
}

// resolve returns the digest a tag names now.
func (r *registryClient) resolve(ctx context.Context, tag string) (string, error) {
	resp, err := r.get(ctx, "manifests", tag, manifestAccept)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	return sha256Digest(raw), nil
}

// platformManifest returns the image manifest for platform, following an index.
func (r *registryClient) platformManifest(ctx context.Context, digest, platform string) (manifestDoc, string, error) {
	wantOS, wantArch, ok := strings.Cut(platform, "/")
	if !ok {
		return manifestDoc{}, "", fmt.Errorf("platform %q must be os/arch, e.g. linux/amd64", platform)
	}
	top, err := r.manifest(ctx, digest)
	if err != nil || len(top.Manifests) == 0 {
		return top, digest, err
	}
	for _, m := range top.Manifests {
		if m.Platform != nil && m.Platform.OS == wantOS && m.Platform.Architecture == wantArch {
			image, err := r.manifest(ctx, m.Digest)
			return image, m.Digest, err
		}
	}
	return manifestDoc{}, "", fmt.Errorf("image index %s has no %s manifest", digest, platform)
}

// manifest fetches a manifest or index and checks it hashes to the digest it
// was asked for, so a registry cannot answer a pinned reference with other
// bytes.
func (r *registryClient) manifest(ctx context.Context, digest string) (manifestDoc, error) {
	resp, err := r.get(ctx, "manifests", digest, manifestAccept)
	if err != nil {
		return manifestDoc{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return manifestDoc{}, err
	}
	if got := sha256Digest(raw); got != digest {
		return manifestDoc{}, fmt.Errorf("manifest %s hashes to %s", digest, got)
	}
	var doc manifestDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return manifestDoc{}, fmt.Errorf("decode manifest %s: %w", digest, err)
	}
	return doc, nil
}

// blob streams a blob into a new file under dir, hashing as it goes, and
// removes the file unless it has the size and digest its manifest gives. Nothing unverified reaches the
// caller, and so nothing unverified reaches the content store.
func (r *registryClient) blob(ctx context.Context, blob descriptor, dir string) (string, error) {
	digest := blob.Digest
	resp, err := r.get(ctx, "blobs", digest, "")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, err := os.CreateTemp(dir, ".layer-*")
	if err != nil {
		return "", err
	}
	name := out.Name()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(resp.Body, blob.Size+1))
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(name)
		return "", fmt.Errorf("download blob %s: %w", digest, err)
	}
	if n != blob.Size {
		os.Remove(name)
		return "", fmt.Errorf("blob %s is not the %d bytes its manifest gives", digest, blob.Size)
	}
	if got := "sha256:" + hex.EncodeToString(h.Sum(nil)); got != digest {
		os.Remove(name)
		return "", fmt.Errorf("blob %s hashes to %s", digest, got)
	}
	return name, nil
}

func sha256Digest(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// fetchImageLayer resolves a digest-pinned image to the single layer that
// carries the controller jar for one platform, downloads it verified, and
// returns its path, media type and a location recording the whole chain:
// index digest, platform, manifest digest and layer digest.
func fetchImageLayer(ctx context.Context, client *http.Client, ref, platform, dir string) (path, mediaType, location string, err error) {
	parsed, err := parseImageRef(ref)
	if err != nil {
		return "", "", "", err
	}
	r := &registryClient{http: client, ref: parsed}
	if err := r.authenticate(ctx); err != nil {
		return "", "", "", err
	}

	image, manifestDigest, err := r.platformManifest(ctx, parsed.digest, platform)
	if err != nil {
		return "", "", "", err
	}
	if len(image.Layers) == 0 {
		return "", "", "", fmt.Errorf("manifest %s lists no layers", manifestDigest)
	}

	// The file a container sees is the one in the topmost layer that has it.
	// A unifi-containers image installs one Network release and upgrades it
	// in a later layer, so the base layer also carries an ace.jar -- an older
	// one. Measured on 6.0.21-rc: the largest layer holds 10.6.109, the
	// upgrade layer above it 11.0.104. Walk from the top down.
	layers := slices.Clone(image.Layers)
	slices.Reverse(layers)
	for _, layer := range layers {
		switch layer.MediaType {
		case ociLayerGzip, ociLayerZstd, dockerLayerGzip:
		default:
			return "", "", "", fmt.Errorf("layer %s has media type %q, which a capture cannot read", layer.Digest, layer.MediaType)
		}
		file, err := r.blob(ctx, layer, dir)
		if err != nil {
			return "", "", "", err
		}
		has, err := layerHasMember(file, layer.MediaType, aceJarMember)
		if err != nil {
			os.Remove(file)
			return "", "", "", fmt.Errorf("read layer %s: %w", layer.Digest, err)
		}
		if !has {
			os.Remove(file)
			continue
		}
		location = fmt.Sprintf("%s/%s@%s?platform=%s&manifest=%s&layer=%s",
			parsed.registry, parsed.repository, parsed.digest, platform, manifestDigest, layer.Digest)
		return file, layer.MediaType, location, nil
	}
	return "", "", "", fmt.Errorf("no layer of %s (%s) contains %s", ref, platform, aceJarMember)
}

func layerHasMember(file, mediaType, member string) (bool, error) {
	f, err := os.Open(file)
	if err != nil {
		return false, err
	}
	defer f.Close()
	var rd io.Reader
	if mediaType == ociLayerZstd {
		zr, err := zstd.NewReader(f)
		if err != nil {
			return false, err
		}
		defer zr.Close()
		rd = zr
	} else {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return false, err
		}
		defer gz.Close()
		rd = gz
	}
	tr := tar.NewReader(rd)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if strings.TrimPrefix(h.Name, "./") == member && h.Typeflag == tar.TypeReg {
			return true, nil
		}
	}
}
