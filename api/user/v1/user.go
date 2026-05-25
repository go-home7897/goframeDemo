package v1

import (
	"demo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateReq struct {
	g.Meta `path:"/user" method:"post" tags:"User" summary:"create user"`
	Name   string `v:"required|length:3,10" dc:"user name"`
	Age    uint   `v:"required|between:18,200" dc:"user age"`
}
type CreateRes struct {
	Id int64 `json:"id"     dc:"user id"`
}
type DeleteReq struct {
	g.Meta `path:"/user/{id}" method:"delete" tags:"User" summary:"delete user"`
	Id     int64 `v:"required"     dc:"user id"`
}
type DeleteRes struct {
	g.Meta `path:"/user{id}" method:"delete" tags:"User" summary:"delete user"`
	Id     int64 `json:"id"     dc:"user id"`
}
type Status int

const (
	StatusOK       Status = 0
	StatusDisabled Status = 1
)

type UpdateReq struct {
	g.Meta `path:"/user/{id}" method:"put" tags:"User" summary:"update user"`
	Id     int64   `v:"required"    dc:"user id"`
	Name   *string `v:"length:3,10" dc:"user name"`
	Age    *uint   `v:"between:18,200" dc:"user age"`
	Status *Status `dc:"user status"`
}
type UpdateRes struct{}
type GetOneReq struct {
	g.Meta `path:"/user/{id}" method:"get" tags:"User" summary:"get user   "`
	Id     int64 `v:"required"    dc:"user id"`
}
type GetOneRes struct {
	*entity.User `dc:"User"`
}
type GetListReq struct {
	g.Meta `path:"/user" method:"get" tags:"User" summary:"get user List  "`
	Age    *uint   `v:"between:18,200" dc:"user age"`
	Status *Status `v:"in:0,1" dc:"user status"`
}
type GetListRes struct {
	List []*entity.User `dc:"User List"`
}
