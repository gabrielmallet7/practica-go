package repositories

import (
	"context"
	"crud_aviones/database"
	"crud_aviones/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AvionRepositoryInterface interface {
	ObtenerAviones(nombre string) ([]model.Avion, error)
	ObtenerAvionPorID(id string) (model.Avion, error)
	InsertarAvion(avion model.Avion) (*mongo.InsertOneResult, error)
	ModificarAvion(avion model.Avion) (*mongo.UpdateResult, error)
	EliminarAvion(id primitive.ObjectID) (*mongo.DeleteResult, error)
}
type AvionRepository struct {
	db database.DB
}

func NewAvionRepository(db database.DB) *AvionRepository {
	return &AvionRepository{
		db: db,
	}
}

func (repository AvionRepository) ObtenerAviones(nombre string) ([]model.Avion, error) {
	collection := repository.db.GetClient().Database("crud_aviones").Collection("aviones")

	var filtro bson.M
	if nombre != "" {
		// Búsqueda por aproximación usando regex (case insensitive)
		filtro = bson.M{"nombre": bson.M{"$regex": nombre, "$options": "i"}}
	} else {
		filtro = bson.M{}
	}

	cursor, err := collection.Find(context.TODO(), filtro)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var aviones []model.Avion
	for cursor.Next(context.Background()) {
		var avion model.Avion
		err := cursor.Decode(&avion)
		if err != nil {
			continue
		}
		aviones = append(aviones, avion)
	}

	return aviones, nil
}

func (repository AvionRepository) ObtenerAvionPorID(id string) (model.Avion, error) {
	collection := repository.db.GetClient().Database("crud_aviones").Collection("aviones")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return model.Avion{}, err
	}

	filtro := bson.M{"_id": objectID}
	var avion model.Avion

	err = collection.FindOne(context.TODO(), filtro).Decode(&avion)
	return avion, err
}

func (repository AvionRepository) InsertarAvion(avion model.Avion) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database("crud_aviones").Collection("aviones")
	resultado, err := collection.InsertOne(context.TODO(), avion)
	return resultado, err
}

func (repository AvionRepository) ModificarAvion(avion model.Avion) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database("crud_aviones").Collection("aviones")

	filtro := bson.M{"_id": avion.ID}
	actualizacion := bson.M{"$set": bson.M{
		"nombre":             avion.Nombre,
		"modelo":             avion.Modelo,
		"cantidad_pasajeros": avion.CantidadPasajeros,
	}}

	resultado, err := collection.UpdateOne(context.TODO(), filtro, actualizacion)
	return resultado, err
}

func (repository AvionRepository) EliminarAvion(id primitive.ObjectID) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database("crud_aviones").Collection("aviones")

	filtro := bson.M{"_id": id}
	resultado, err := collection.DeleteOne(context.TODO(), filtro)
	return resultado, err
}
