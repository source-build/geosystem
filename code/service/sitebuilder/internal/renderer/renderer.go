package renderer

import "context"

type Renderer interface {
	Render(ctx context.Context, siteSpec []byte) (Artifact, error)
}

type Artifact struct {
	Content     []byte
	ContentType string
	Checksum    string
}

type Store interface {
	Save(ctx context.Context, artifact Artifact) (storageKey, accessURL string, err error)
}
