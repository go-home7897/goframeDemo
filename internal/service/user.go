package service

import (
	"context"
	"demo/internal/model/do"
	"demo/internal/model/entity"
)

//1.定义接口
type IUser interface { 
	GetList(ctx context.Context) (users []entity.User, err error)
	Add(ctx context.Context, user do.User) (err error)
	Edit(ctx context.Context, user do.User) (err error)
	Del(ctx context.Context) (err error)
}
//2.定义接口变量
var localUser IUser

//定义一个获取接口实例的函数
func User () IUser { 
	if localUser == nil {
		panic("请注册接口")
	}
	return localUser
}
//4.定义一个接口实现的注册方法
func RegisterUser(i IUser) { 
	localUser = i
}