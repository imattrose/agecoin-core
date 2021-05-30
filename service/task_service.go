package service

import (
	"context"
	"errors"

	"github.com/imattrose/agecoin-core/graph/model"
	"github.com/imattrose/agecoin-core/middleware"
)

func (s *Service) AddTask(ctx context.Context, input model.AddTaskInput) (*model.Task, error) {
	user, err := middleware.GetCurrentUserFromCTX(ctx)

	if err != nil {
		return nil, errors.New(err.Error())
	}

	task := &model.Task{
		UserID: user.ID,
		Title: input.Title,
		Description: input.Description,
		DefaultCoins: input.DefaultCoins,
	}

	s.Task.CreateTask(task)
	
	return task, nil
}