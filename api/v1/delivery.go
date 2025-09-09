package delivery

import (
	"context"
	"net/http"

	"github.com/adhyttungga/go-grpc-practice/internal/model/entity"
	pb "github.com/adhyttungga/go-grpc-practice/internal/pb"
	"github.com/adhyttungga/go-grpc-practice/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	pb.UnimplementedProductGapiServer
	Repository repository.ProductRepository
}

func NewServer(repo repository.ProductRepository) *server {
	return &server{
		Repository: repo,
	}
}

func (s *server) InsertProduct(ctx context.Context, input *pb.InsertProductRequest) (*pb.InsertProductResponse, error) {
	data := entity.Product{
		Name:        input.Name,
		Price:       input.Price,
		IsAvailable: input.IsAvailable,
		CreatedBy:   "system",
		UpdatedBy:   "system",
	}

	product, err := s.Repository.InsertProduct(data)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	resp := pb.InsertProductResponse{
		Meta: &pb.Meta{
			Code:    http.StatusAccepted,
			Message: "Accepted",
		},
		Data: &pb.ProductDBResponse{
			Id:          product.Id,
			Name:        product.Name,
			Price:       product.Price,
			IsAvailable: product.IsAvailable,
			CreatedAt:   product.CreatedAt,
			CreatedBy:   product.CreatedBy,
			UpdatedAt:   product.UpdatedAt,
			UpdatedBy:   product.UpdatedBy,
		},
	}

	return &resp, nil
}

func (s *server) GetListProducts(ctx context.Context, input *pb.GetListProductsRequest) (*pb.GetListProductsResponse, error) {
	if input.Page < 1 {
		input.Page = 1
	}

	if input.Limit < 1 {
		input.Limit = 10
	}

	filter := map[string]interface{}{
		"name": input.Name,
	}

	products, pagination, err := s.Repository.GetListProducts(int(input.Limit), int(input.Page), input.Sorting, input.Direction, filter)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	var resp []*pb.ProductDBResponse
	for _, val := range products {
		product := pb.ProductDBResponse{
			Id:          val.Id,
			Name:        val.Name,
			Price:       val.Price,
			IsAvailable: val.IsAvailable,
			CreatedAt:   val.CreatedAt,
			CreatedBy:   val.CreatedBy,
			UpdatedAt:   val.UpdatedAt,
			UpdatedBy:   val.UpdatedBy,
		}

		resp = append(resp, &product)
	}

	result := pb.GetListProductsResponse{
		Meta: &pb.Meta{
			Code:    http.StatusOK,
			Message: "Success",
			Kind: &pb.Meta_Pagination{
				Pagination: &pb.Pagination{
					Page:         int64(pagination.Page),
					Limit:        int64(pagination.Limit),
					TotalPage:    int64(pagination.TotalPage),
					TotalRecords: pagination.TotalRecords,
				},
			},
		},
		Data: resp,
	}

	return &result, nil
}

func (s *server) GetProductById(ctx context.Context, input *pb.GetProductByIdRequest) (*pb.GetProductByIdResponse, error) {
	if input.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product id is empty")
	}

	product, err := s.Repository.GetProductById(input.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result := pb.GetProductByIdResponse{
		Meta: &pb.Meta{
			Code:    http.StatusOK,
			Message: "Success",
		},
		Data: &pb.ProductDBResponse{
			Id:          product.Id,
			Name:        product.Name,
			Price:       product.Price,
			IsAvailable: product.IsAvailable,
			CreatedAt:   product.CreatedAt,
			CreatedBy:   product.CreatedBy,
			UpdatedAt:   product.UpdatedAt,
			UpdatedBy:   product.UpdatedBy,
		},
	}
	return &result, nil
}

func (s *server) UpdateProductById(ctx context.Context, input *pb.UpdateProductByIdRequest) (*pb.UpdateProductByIdResponse, error) {
	if input.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product id is empty")
	}

	newData := map[string]interface{}{
		"is_available": input.IsAvailable,
	}

	product, err := s.Repository.UpdateProductById(input.Id, newData)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result := pb.UpdateProductByIdResponse{
		Meta: &pb.Meta{
			Code:    http.StatusOK,
			Message: "Success",
		},
		Data: &pb.ProductDBResponse{
			Id:          product.Id,
			Name:        product.Name,
			Price:       product.Price,
			IsAvailable: product.IsAvailable,
			CreatedAt:   product.CreatedAt,
			CreatedBy:   product.CreatedBy,
			UpdatedAt:   product.UpdatedAt,
			UpdatedBy:   product.UpdatedBy,
		},
	}

	return &result, nil
}

func (s *server) DeleteProductById(ctx context.Context, input *pb.DeleteProductByIdRequest) (*pb.DeleteProductByIdResponse, error) {
	if input.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "product id is empty")
	}

	if err := s.Repository.DeleteProductById(input.Id); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result := pb.DeleteProductByIdResponse{
		Meta: &pb.Meta{
			Code:    http.StatusOK,
			Message: "Success",
		},
	}

	return &result, nil
}
