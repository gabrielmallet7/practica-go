package repositories

import (
	"context"
	"crud_productos/database" // usamos la interfaz DB
	"crud_productos/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProductoRepositoryInterface interface {
	ObtenerProductos(nombre string) ([]model.Producto, error) // búsqueda con filtros dinámicos
	ObtenerProductoPorID(id string) (model.Producto, error)   // buscar por ObjectID
	InsertarProducto(producto model.Producto) (*mongo.InsertOneResult, error)
	ModificarProducto(producto model.Producto) (*mongo.UpdateResult, error)
	EliminarProducto(id primitive.ObjectID) (*mongo.DeleteResult, error)
}

type ProductoRepository struct {
	db database.DB
}

func NewProductoRepository(db database.DB) *ProductoRepository {
	return &ProductoRepository{
		db: db,
	}
}

func (r *ProductoRepository) ObtenerProductos(nombre string) ([]model.Producto, error) {
	collection := r.db.GetClient().Database("ejemplo").Collection("productos")

	var filtro bson.M
	if nombre != "" {
		filtro = bson.M{"nombre": bson.M{"$regex": nombre, "$options": "i"}}
	} else {
		filtro = bson.M{}
	}

	cursor, err := collection.Find(context.TODO(), filtro)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var productos []model.Producto
	for cursor.Next(context.Background()) {
		var producto model.Producto
		if err := cursor.Decode(&producto); err != nil {
			continue
		}
		productos = append(productos, producto)
	}

	return productos, nil
}
