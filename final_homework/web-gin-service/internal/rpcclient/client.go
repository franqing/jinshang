package rpcclient

import (
	"fmt"

	pb "logic-grpc-service/pkg/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Clients 持有所有 Logic gRPC 服务的客户端，单实例共享底层连接。
type Clients struct {
	Conn        *grpc.ClientConn
	Auth        pb.AuthServiceClient
	Job         pb.JobServiceClient
	Candidate   pb.CandidateServiceClient
	Application pb.ApplicationServiceClient
	Chat        pb.ChatServiceClient
}

func Dial(addr string) (*Clients, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallSendMsgSize(20*1024*1024),
			grpc.MaxCallRecvMsgSize(20*1024*1024),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}
	return &Clients{
		Conn:        conn,
		Auth:        pb.NewAuthServiceClient(conn),
		Job:         pb.NewJobServiceClient(conn),
		Candidate:   pb.NewCandidateServiceClient(conn),
		Application: pb.NewApplicationServiceClient(conn),
		Chat:        pb.NewChatServiceClient(conn),
	}, nil
}

func (c *Clients) Close() error {
	if c.Conn != nil {
		return c.Conn.Close()
	}
	return nil
}
