package service

import (
	"context"

	"clean-architecture/internal/infra/grpc/pb"
	"clean-architecture/internal/usecase"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	ListOrdersUseCase *usecase.ListOrdersUseCase
}

func NewOrderService(listOrdersUseCase *usecase.ListOrdersUseCase) *OrderService {
	return &OrderService{ListOrdersUseCase: listOrdersUseCase}
}

func (s *OrderService) ListOrders(ctx context.Context, in *pb.Blank) (*pb.OrderList, error) {
	orders, err := s.ListOrdersUseCase.Execute()
	if err != nil {
		return nil, err
	}

	pbOrders := make([]*pb.Order, len(orders))
	for i, order := range orders {
		pbOrders[i] = &pb.Order{
			Id:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		}
	}

	return &pb.OrderList{Orders: pbOrders}, nil
}
