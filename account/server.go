package account

import (
	"context"
	"fmt"
	"net"

	"github.com/harshvardha/go-microservice-proj/account/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type grpcServer struct {
	pb.UnimplementedAccountServiceServer
	service Service
}

func ListenGRPC(service Service, port int) error {
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}

	server := grpc.NewServer()
	pb.RegisterAccountServiceServer(server, &grpcServer{
		service:                           service,
		UnimplementedAccountServiceServer: pb.UnimplementedAccountServiceServer{},
	})
	reflection.Register(server)
	return server.Serve(listen)
}

func (s *grpcServer) PostAccount(ctx context.Context, request *pb.PostAccountRequest) (*pb.PostAccountResponse, error) {
	acc, err := s.service.PostAccount(ctx, request.Name)
	if err != nil {
		return nil, err
	}

	return &pb.PostAccountResponse{
		Account: &pb.Account{
			Id:   acc.ID,
			Name: acc.Name,
		},
	}, nil
}

func (s *grpcServer) GetAccount(ctx context.Context, request *pb.GetAccountRequest) (*pb.GetAccountResponse, error) {
	acc, err := s.service.GetAccount(ctx, request.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetAccountResponse{
		Account: &pb.Account{
			Id:   acc.ID,
			Name: acc.Name,
		},
	}, nil
}

func (s *grpcServer) GetAccounts(ctx context.Context, request *pb.GetAccountsRequest) (*pb.GetAccountsResponse, error) {
	accountList, err := s.service.GetAccounts(ctx, request.Skip, request.Take)
	if err != nil {
		return nil, err
	}

	accounts := []*pb.Account{}
	for _, account := range accountList {
		accounts = append(accounts, &pb.Account{
			Id:   account.ID,
			Name: account.Name,
		})
	}
	return &pb.GetAccountsResponse{
		Accounts: accounts,
	}, nil
}
