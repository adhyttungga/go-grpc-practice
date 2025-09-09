package repository

import (
	"errors"
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/adhyttungga/go-grpc-practice/internal/model/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductRepositoryImpl struct {
	DB *gorm.DB
}

type ProductRepository interface {
	InsertProduct(product entity.Product) (*entity.Product, error)
	GetListProducts(limit int, page int, sorting string, direction string, filter map[string]any) ([]entity.Product, *entity.Pagination, error)
	GetProductById(id string) (*entity.Product, error)
	UpdateProductById(id string, input map[string]any) (*entity.Product, error)
	DeleteProductById(id string) error
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &ProductRepositoryImpl{
		DB: db,
	}
}

func (r *ProductRepositoryImpl) InsertProduct(product entity.Product) (*entity.Product, error) {
	if err := r.DB.Create(&product).Error; err != nil {
		log.Printf("error create product: %v", err)
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepositoryImpl) GetListProducts(limit int, page int, sorting string, direction string, filter map[string]any) ([]entity.Product, *entity.Pagination, error) {
	var (
		products   []entity.Product
		pagination entity.Pagination
	)

	query := r.DB

	if filter["name"].(string) != "" {
		query = query.Where("name = ?", filter["name"].(string))
	}

	pagination.Limit = limit
	pagination.Page = page

	if !strings.EqualFold(direction, "asc") {
		direction = "asc"
	}

	query = query.Order(fmt.Sprintf("%s %s", sorting, direction))

	if err := query.Scopes(r.Paginate(products, &pagination, query, int64(len(products)))).Find(&products).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil
		}

		log.Printf("error get list products: %v", err)
		return nil, nil, err
	}

	return products, &pagination, nil
}

func (r *ProductRepositoryImpl) GetProductById(id string) (*entity.Product, error) {
	var product entity.Product

	if err := r.DB.Model(&entity.Product{}).Where("id = ?", id).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		log.Printf("error get product by id: %v", err)
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepositoryImpl) UpdateProductById(id string, input map[string]any) (*entity.Product, error) {
	var product entity.Product

	err := r.DB.
		Model(&product).
		Where("id = ?", id).
		Clauses(clause.Returning{}).
		Updates(input).
		Error

	if err != nil {
		log.Printf("error update product by id: %v", err)
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepositoryImpl) DeleteProductById(id string) error {
	err := r.DB.
		Where("id = ?", id).
		Delete(&entity.Product{}).
		Error

	if err != nil {
		log.Printf("error delete product by id: %v", err)
		return err
	}

	return nil
}

func (r *ProductRepositoryImpl) Paginate(value any, pagination *entity.Pagination, db *gorm.DB, currRecord int64) func(db *gorm.DB) *gorm.DB {
	var totalRecords int64
	db.Model(value).Count(&totalRecords)

	pagination.TotalRecords = totalRecords
	pagination.TotalPage = int(math.Ceil(float64(totalRecords) / float64(pagination.GetLimit())))
	pagination.Records = int64(pagination.Limit*(pagination.Page-1)) + int64(currRecord)

	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(pagination.GetOffset()).Limit(pagination.GetLimit())
	}
}
