package initializers

import (
	"fmt"
	"log"
	"net"
	"os"

	handler "beholder/gen/beholder_outer_v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

var BeholderHandler handler.BeholderOuterServiceClient

func ConnectGRPC(url string, registerFunc func(server *grpc.Server)) (*grpc.ClientConn, *grpc.Server, net.Listener, error) {
	lis, err := net.Listen(os.Getenv("GRPC_NETWORK"), ":"+os.Getenv("GRPC_PORT"))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to listen: %w", err)
	}

	s := grpc.NewServer()
	reflection.Register(s)
	registerFunc(s)

	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		defer func() {
			if closeErr := lis.Close(); closeErr != nil {
				log.Println("failed to close net.Listener: " + closeErr.Error())
			}
		}()
		return nil, nil, nil, fmt.Errorf("failed to initialize client: %w", err)
	}

	BeholderHandler = handler.NewBeholderOuterServiceClient(conn)

	return conn, s, lis, nil
}
