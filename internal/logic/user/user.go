package logic

import (
	"context"
	"demo/internal/dao"
	"demo/internal/model/do"
	"demo/internal/model/entity"
	"demo/internal/service"
)

func init() {
	service.RegisterUser(&sUser{})
}

type sUser struct {
}

// Add implements [service.IUser].
func (s *sUser) Add(ctx context.Context, user do.User) (err error) {
	panic("unimplemented")
}

// Del implements [service.IUser].
func (s *sUser) Del(ctx context.Context) (err error) {
	panic("unimplemented")
}

// Edit implements [service.IUser].
func (s *sUser) Edit(ctx context.Context, user do.User) (err error) {
	panic("unimplemented")
}

// GetList implements [service.IUser].
func (s *sUser) GetList(ctx context.Context) (users []entity.User, err error) {
	err = dao.User.Ctx(ctx).Scan(&users)
	return
}
