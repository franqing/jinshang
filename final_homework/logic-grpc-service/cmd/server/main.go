package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"logic-grpc-service/internal/aiclient"
	"logic-grpc-service/internal/config"
	"logic-grpc-service/internal/dao"
	"logic-grpc-service/internal/ossutil"
	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/pkg/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config yaml")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("[logic] load config: %v", err)
	}

	d, err := dao.New(cfg.MySQL.DSN)
	if err != nil {
		log.Fatalf("[logic] init dao: %v", err)
	}

	oc, err := ossutil.New(cfg.OSS)
	if err != nil {
		log.Fatalf("[logic] init oss: %v", err)
	}

	ai, err := aiclient.New(cfg.AI)
	if err != nil {
		log.Fatalf("[logic] init ai client: %v", err)
	}

	lis, err := net.Listen("tcp", cfg.Server.GRPCAddr)
	if err != nil {
		log.Fatalf("[logic] listen: %v", err)
	}

	s := grpc.NewServer(
		grpc.MaxRecvMsgSize(20*1024*1024),
		grpc.MaxSendMsgSize(20*1024*1024),
	)
	pb.RegisterAuthServiceServer(s, service.NewAuthService(d))
	pb.RegisterJobServiceServer(s, service.NewJobService(d))
	pb.RegisterCandidateServiceServer(s, service.NewCandidateService(d, oc))
	pb.RegisterApplicationServiceServer(s, service.NewApplicationService(d))
	pb.RegisterChatServiceServer(s, service.NewChatService(d, ai))
	reflection.Register(s)

	log.Printf("[logic] gRPC listening on %s", cfg.Server.GRPCAddr)
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("[logic] serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("[logic] shutting down gracefully...")
	s.GracefulStop()
}
