package repository

import (
	"auri/internal/model"
	"context"
)

type ArtifactRepository interface {
	Get(ctx context.Context) ([]model.Artifact, error)
	GetById(ctx context.Context, id string) (model.Artifact, error)
	Create(ctx context.Context, artifact model.Artifact) (model.Artifact, error)
	Update(ctx context.Context, artifact model.Artifact, id string) (model.Artifact, error)
	Delete(ctx context.Context, id string) (bool, error)
}
