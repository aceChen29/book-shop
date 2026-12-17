package handler_order

import (
	"context"
	"strings"

	"github.com/cloudwego/biz-demo/book-shop/app/facade/model"
	"github.com/cloudwego/biz-demo/book-shop/pkg/errno"
	"github.com/cloudwego/hertz/pkg/app"
)

func CreateOrderV2(ctx context.Context, c *app.RequestContext) {
	var req model.CreateOrderV2Req
	if err := c.BindAndValidate(&req); err != nil {
		model.SendResponse(c, errno.ConvertErr(err), nil)
		return
	}

	// 3. 校验购买数量
	if req.StockNum <= 0 {
		model.SendResponse(c, errno.ParamErr, nil)
		return
	}

	if strings.TrimSpace(req.Address) == "" {
		model.SendResponse(c, errno.ParamErr, nil)
		return
	}

	if req.ProductId == "" {
		model.SendResponse(c, errno.ParamErr, nil)
		return
	}
	// 4. 调用订单服务创建订单
	// TODO: Implement the logic to create the order using the order service
	model.SendResponse(c, nil, map[string]string{
		"message": "Order created successfully",
	})

}
