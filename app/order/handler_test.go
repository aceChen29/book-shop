package main

import (
	"context"
	"testing"

	"github.com/cloudwego/biz-demo/book-shop/kitex_gen/cwg/bookshop/order"
	"github.com/cloudwego/biz-demo/book-shop/pkg/errno"
)

func TestCreateOrderRejectsNonPositiveStock(t *testing.T) {
	service := new(OrderServiceImpl)
	for _, quantity := range []int64{0, -1} {
		req := &order.CreateOrderReq{
			UserId:    1,
			ProductId: 1001,
			Address:   "Beijing",
			StockNum:  quantity,
		}
		resp, err := service.CreateOrder(context.Background(), req)
		if err != nil {
			t.Fatalf("stock_num=%d: %v", quantity, err)
		}
		if resp.BaseResp == nil || resp.BaseResp.StatusCode != errno.ParamErrCode {
			t.Errorf("stock_num=%d: expected parameter error, got %+v", quantity, resp.BaseResp)
		}
	}
}
