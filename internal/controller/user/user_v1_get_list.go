package user

import (
	"context"

	"demo/api/user/v1"
	"demo/internal/dao"
	"demo/internal/model/do"
	"demo/internal/service"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) GetList(ctx context.Context, req *v1.GetListReq) (res *v1.GetListRes, err error) {
	res = &v1.GetListRes{}
	err = dao.User.Ctx(ctx).Where(do.User{
		Age: req.Age,
		Status: req.Status,
	}).Scan(&res.List)

	
	return 
}

func (c *ControllerV1) DB ( req *ghttp.Request) {
	users, err :=service.User().GetList(req.Context())
	if err ==nil{
		req.Response.WriteJson(users)
	}else{
		req.Response.Writeln("发生错误"+err.Error())
	}
}