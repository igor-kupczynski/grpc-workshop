package cataloggrpc

import (
	"context"
	"io"
	"net"
	"testing"

	catalogv1 "github.com/igor-kupczynski/grpc-workshop/go/gen/catalog/v1"
	"github.com/igor-kupczynski/grpc-workshop/go/internal/catalog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestGetProductHappyPath(t *testing.T) {

	// Setup in-mem server
	listener := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	catalogv1.RegisterCatalogServiceServer(srv, &Server{})
	go srv.Serve(listener)
	t.Cleanup(func() {
		srv.Stop()
	})

	// Setup client
	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	defer conn.Close()

	client := catalogv1.NewCatalogServiceClient(conn)

	// Call RPC
	response, err := client.GetProduct(context.Background(), &catalogv1.GetProductRequest{Sku: "notebook"})
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}

	if response.Product.Sku != "notebook" {
		t.Fatalf("Product.Sku = %q, want notebook", response.Product.Sku)
	}
}

func TestListProductsHappyPath(t *testing.T) {
	// Setup in-mem server
	listener := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	catalogv1.RegisterCatalogServiceServer(srv, &Server{})
	go srv.Serve(listener)
	t.Cleanup(func() {
		srv.Stop()
	})

	// Setup client
	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	defer conn.Close()

	client := catalogv1.NewCatalogServiceClient(conn)

	// Call RPC
	stream, err := client.ListProducts(context.Background(), &catalogv1.ListProductsRequest{})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}

	// Assert
	products := []*catalogv1.Product{}
	for {
		product, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Recv: %v", err)
		}
		products = append(products, product)
	}

	// Assert
	expectedProducts := catalog.ListProducts()
	if len(products) != len(expectedProducts) {
		t.Fatalf("ListProducts = %d products, want %d", len(products), len(expectedProducts))
	}
	for i, product := range products {
		if product.Sku != expectedProducts[i].SKU {
			t.Fatalf("Product[%d].Sku = %q, want %q", i, product.Sku, expectedProducts[i].SKU)
		}
	}
}

type unreliableServer struct {
	catalogv1.UnimplementedCatalogServiceServer
}

func (s *unreliableServer) ListProducts(request *catalogv1.ListProductsRequest, stream catalogv1.CatalogService_ListProductsServer) error {
	for i, product := range catalog.ListProducts() {
		if i >= 1 {
			return status.Error(codes.Unavailable, "boom")
		}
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

func TestListProductsUnreliable(t *testing.T) {
	// Setup in-mem server
	listener := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	catalogv1.RegisterCatalogServiceServer(srv, &unreliableServer{})
	go srv.Serve(listener)
	t.Cleanup(func() {
		srv.Stop()
	})

	// Setup client
	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	defer conn.Close()

	client := catalogv1.NewCatalogServiceClient(conn)

	// Call RPC
	stream, err := client.ListProducts(context.Background(), &catalogv1.ListProductsRequest{})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}

	// Assert that the first product is received and the second is not
	product, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv: %v", err)
	}
	if product.Sku != catalog.ListProducts()[0].SKU {
		t.Fatalf("Product.Sku = %q, want %q", product.Sku, catalog.ListProducts()[0].SKU)
	}

	_, err = stream.Recv()
	if err == nil {
		t.Fatal("Recv: expected an error after the partial stream, got nil")
	}
	if err == io.EOF {
		t.Fatal("Recv: expected Unavailable, got a clean io.EOF")
	}
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("Recv status = %v, want %v", status.Code(err), codes.Unavailable)
	}
}
