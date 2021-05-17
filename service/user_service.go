package service

import (
	"context"

	"github.com/imattrose/agecoin-core/graph/model"
	"github.com/imattrose/agecoin-core/middleware"
)

func (s *Service) GetUserInfo(ctx context.Context) (*model.User, error) {
	user, _ := middleware.GetCurrentUserFromCTX(ctx)
	return user, nil
}
