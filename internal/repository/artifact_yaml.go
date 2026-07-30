package repository

import (
	"auri/internal/model"
	"context"
)

type YamlArtifactRepository struct {
}

func (y *YamlArtifactRepository) Get(ctx context.Context) ([]model.Artifact, error) {
	return make([]model.Artifact, 0), nil
}

func (y *YamlArtifactRepository) GetById(ctx context.Context, id string) (model.Artifact, error) {
	return model.Artifact{}, nil
}

func (y *YamlArtifactRepository) Create(ctx context.Context, artifact model.Artifact) (model.Artifact, error) {
	return model.Artifact{}, nil
}

func (y *YamlArtifactRepository) Update(ctx context.Context, artifact model.Artifact, id string) (model.Artifact, error) {
	return model.Artifact{}, nil
}

func (y *YamlArtifactRepository) Delete(ctx context.Context, id string) (bool, error) {
	return false, nil
}
