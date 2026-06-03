// Package cataloggrpc is completed during Koan 2.
package cataloggrpc

import (
	"context"
	"errors"
	"fmt"
	"net"

	catalogv1 "github.com/igor-kupczynski/grpc-workshop/go/gen/catalog/v1"
	"github.com/igor-kupczynski/grpc-workshop/go/internal/catalog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type Server struct {
	catalogv1.UnimplementedCatalogServiceServer
}

func (s *Server) GetProduct(ctx context.Context, request *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error) {
	product, err := catalog.GetProduct(request.GetSku())
	if errors.Is(err, catalog.ErrProductNotFound) {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &catalogv1.GetProductResponse{
		Product: &catalogv1.Product{
			Sku:            product.SKU,
			Name:           product.Name,
			UnitPriceCents: int32(product.UnitPriceCents),
		},
	}, nil
}

func (s *Server) ListProducts(request *catalogv1.ListProductsRequest, stream catalogv1.CatalogService_ListProductsServer) error {
	for _, product := range catalog.ListProducts() {
		if err := stream.Send(&catalogv1.Product{
			Sku:            product.SKU,
			Name:           product.Name,
			UnitPriceCents: int32(product.UnitPriceCents),
		}); err != nil {
			return err
		}
	}
	return nil
}

func Serve(address string) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	srv := grpc.NewServer()
	catalogv1.RegisterCatalogServiceServer(srv, &Server{})
	reflection.Register(srv)

	return srv.Serve(lis)
}
