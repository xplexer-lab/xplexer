package usecases

import (
	"context"

	"github.com/xplexer-lab/xplexer/pkg/xkit/entity"
	"github.com/xplexer-lab/xplexer/pkg/xkit/restapi"
)

type ProjectGetIn struct {
	ID entity.Id `path:"id"`
}

var projectGet = restapi.Operation(
	restapi.WithHandler(func(ctx context.Context, in ProjectGetIn) (*ProjectDto, error) {
		repos, err := Repos(ctx)
		if err != nil {
			return nil, err
		}

		project, err := repos.Projects.FindOne(ctx, in.ID)
		if err != nil {
			return nil, err
		}

		return newProjectDto(project), nil
	}),
)
