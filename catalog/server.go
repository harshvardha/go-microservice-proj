package catalog

import (
	"context"
	"fmt"
	"net"

	"github.com/harshvardha/go-microservice-proj/catalog/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type grpcServer struct {
	pb.UnimplementedCatalogServiceServer
	service Service
}

func ListenGRPC(service Service, port int) error {
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}

	server := grpc.NewServer()
	pb.RegisterCatalogServiceServer(server, &grpcServer{
		service:                           service,
		UnimplementedCatalogServiceServer: pb.UnimplementedCatalogServiceServer{},
	})
	reflection.Register(server)
	return server.Serve(listen)
}

func (s *grpcServer) PostProduct(ctx context.Context, request *pb.PostProductRequest) (*pb.PostProductResponse, error) {
	product, err := s.service.PostProduct(ctx, request.Name, request.Description, request.Price)
	if err != nil {
		return nil, err
	}

	return &pb.PostProductResponse{
		Product: &pb.Product{
			Id:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
		},
	}, nil
}

func (s *grpcServer) GetProduct(ctx context.Context, request *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	product, err := s.service.GetProduct(ctx, request.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetProductResponse{
		Product: &pb.Product{
			Id:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
		},
	}, nil
}

func (s *grpcServer) GetProducts(ctx context.Context, request *pb.GetProductsRequest) (*pb.GetProductsResponse, error) {
	res := []Product{}
	var err error
	if request.Query != "" {
		res, err = s.service.SearchProducts(ctx, request.Query, request.Skip, request.Take)
	} else if len(request.Ids) != 0 {
		res, err = s.service.GetProductsByIDs(ctx, request.Ids)
	} else {
		res, err = s.service.GetProducts(ctx, request.Skip, request.Take)
	}

	if err != nil {
		return nil, err
	}

	products := []*pb.Product{}
	for _, p := range res {
		products = append(products, &pb.Product{
			Id:          p.ID,
			Description: p.Description,
			Name:        p.Name,
			Price:       p.Price,
		})
	}

	return &pb.GetProductsResponse{
		Products: products,
	}, nil
}
