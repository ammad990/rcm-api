package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"runtime"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"

	"github.com/AR-Proactive/workflows-api/config"
	"github.com/AR-Proactive/workflows-api/database_connection"
	pb "github.com/AR-Proactive/workflows-api/download-grpc"

	downloadBalancesHandlers "github.com/AR-Proactive/workflows-api/handlers/download"
	tasks "github.com/AR-Proactive/workflows-api/handlers/tasks"
	workflows "github.com/AR-Proactive/workflows-api/handlers/workflows"
	"github.com/AR-Proactive/workflows-api/handlers/workflows_templates"

	"github.com/joho/godotenv"
)

var (
	DB *sql.DB
)

type server struct {
	pb.UnimplementedDownloadArAgingServiceServer
	db *sql.DB
}

func (s *server) SendMessage(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	filters := req.Filters
	companyId := req.CompanyId
	userId := req.UserId
	fileType := req.FileType
	requestName := req.RequestName

	var filename string
	var file []byte
	var err error

	switch fileType {
	case "csv":
		switch requestName {
		case "WORKFLOWS":
			file, filename = workflows.GetCSVFile(s.db, filters, companyId, userId)
		case "TASK_INBOX":
			// For now task inbox is only using the excel file.
			file, filename = tasks.GetExcelFile(s.db, filters, companyId, userId)
		case "WORKFLOWS_TEMPLATES":
			file, filename = workflows_templates.GetCSVFile(s.db, filters, companyId, userId)
		default:
			file, filename = downloadBalancesHandlers.GetCSVFile(s.db, filters, companyId, userId)
		}
	case "xlsx":
		switch requestName {
		case "WORKFLOWS":
			file, filename = workflows.GetExcelFile(s.db, filters, companyId, userId)
		case "TASK_INBOX":
			file, filename = tasks.GetExcelFile(s.db, filters, companyId, userId)
		case "WORKFLOWS_TEMPLATES":
			file, filename = workflows_templates.GetExcelFile(s.db, filters, companyId, userId)
		default:
			file, filename = downloadBalancesHandlers.GetExcelFile(s.db, filters, companyId, userId)
		}
	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}

	if err != nil {
		return nil, fmt.Errorf("error generating file: %v", err)
	}

	return &pb.Response{
		Filename: filename,
		File:     file,
	}, nil
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	runtime.GOMAXPROCS(runtime.NumCPU())
	cfg := config.LoadConfig()
	db := database_connection.InitDB(cfg, DB)

	os.Setenv("TZ", "America/Chicago")

	grpcPort, err := strconv.Atoi(cfg.GrpcPort)
	if err != nil {
		grpcPort = 50051
		err = nil
	}

	var (
		port = flag.Int("port", grpcPort, "The server port")
	)

	defer db.Close()

	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterDownloadArAgingServiceServer(s, &server{
		db: db,
	})
	log.Printf("server listening at %v", lis.Addr())

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
