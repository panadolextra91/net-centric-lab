package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net"

	calcpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type calculatorServer struct {
	calcpb.UnimplementedCalculatorServer
	history []string // Store calculation history
}

func (s *calculatorServer) Calculate(ctx context.Context, req *calcpb.CalculateRequest) (*calcpb.CalculateResponse, error) {
	log.Printf("Calculate: %.2f %s %.2f", req.A, req.Operation, req.B)

	var result float32

	// Implement operations
	switch req.Operation {
	case "add":
		result = req.A + req.B
	case "subtract":
		result = req.A - req.B
	case "multiply":
		result = req.A * req.B
	case "divide":
		if req.B == 0 {
			return nil, status.Errorf(codes.InvalidArgument, "cannot divide by zero")
		}
		result = req.A / req.B
	default:
		return nil, status.Errorf(codes.InvalidArgument, "unknown operation: %s", req.Operation)
	}

	// Add to history
	historyEntry := fmt.Sprintf("%.2f %s %.2f = %.2f", req.A, req.Operation, req.B, result)
	s.history = append(s.history, historyEntry)

	return &calcpb.CalculateResponse{
		Result:    result,
		Operation: req.Operation,
	}, nil
}

func (s *calculatorServer) SquareRoot(ctx context.Context, req *calcpb.SquareRootRequest) (*calcpb.SquareRootResponse, error) {
	log.Printf("SquareRoot: %.2f", req.Number)

	// Check if number is negative
	if req.Number < 0 {
		return nil, status.Errorf(codes.InvalidArgument,
			"cannot calculate square root of negative number: %.2f", req.Number)
	}

	// Calculate square root
	result := float32(math.Sqrt(float64(req.Number)))

	// Add to history
	historyEntry := fmt.Sprintf("sqrt(%.2f) = %.2f", req.Number, result)
	s.history = append(s.history, historyEntry)

	return &calcpb.SquareRootResponse{Result: result}, nil
}

func (s *calculatorServer) GetHistory(ctx context.Context, req *calcpb.HistoryRequest) (*calcpb.HistoryResponse, error) {
	log.Println("GetHistory called")

	return &calcpb.HistoryResponse{
		Calculations: s.history,
		Count:        int32(len(s.history)),
	}, nil
}

func main() {
	// Create listener on port 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register Calculator service
	calcpb.RegisterCalculatorServer(grpcServer, &calculatorServer{})

	log.Println("gRPC Calculator server listening on :50051")

	// Start serving
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
