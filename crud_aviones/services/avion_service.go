package services

import (
	"crud_aviones/dto"
	"crud_aviones/repositories"
	"crud_aviones/utils"
	"errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AvionInterface interface {
	CreateAvion(avion dto.AvionRequest) (dto.AvionResponse, error)
	GetAvionByID(id string) (dto.AvionResponse, error)
	UpdateAvion(id string, avion dto.AvionRequest) (dto.AvionResponse, error)
	DeleteAvion(id string) error
	SearchAviones(search dto.SearchRequest) ([]dto.AvionResponse, error)
}

type AvionService struct {
	repository repositories.AvionRepositoryInterface
}

func NewAvionService(repository repositories.AvionRepositoryInterface) *AvionService {
	return &AvionService{
		repository: repository,
	}
}

func (service *AvionService) CreateAvion(avion dto.AvionRequest) (dto.AvionResponse, error) {
	modelAvion := utils.ConvertRequestToModel(avion)

	result, err := service.repository.InsertarAvion(modelAvion)
	if err != nil {
		return dto.AvionResponse{}, err
	}

	// Obtener el avión insertado para devolver la respuesta completa
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		modelAvion.ID = oid
		return utils.ConvertModelToResponse(modelAvion), nil
	}

	return dto.AvionResponse{}, errors.New("error al obtener ID del avión insertado")
}

func (service *AvionService) GetAvionByID(id string) (dto.AvionResponse, error) {
	avion, err := service.repository.ObtenerAvionPorID(id)
	if err != nil {
		return dto.AvionResponse{}, errors.New("avión no encontrado")
	}

	return utils.ConvertModelToResponse(avion), nil
}

func (service *AvionService) UpdateAvion(id string, avion dto.AvionRequest) (dto.AvionResponse, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return dto.AvionResponse{}, errors.New("ID inválido")
	}

	modelAvion := utils.ConvertRequestToModel(avion)
	modelAvion.ID = objectID

	_, err = service.repository.ModificarAvion(modelAvion)
	if err != nil {
		return dto.AvionResponse{}, err
	}

	return utils.ConvertModelToResponse(modelAvion), nil
}

func (service *AvionService) DeleteAvion(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID inválido")
	}

	_, err = service.repository.EliminarAvion(objectID)
	return err
}

func (service *AvionService) SearchAviones(search dto.SearchRequest) ([]dto.AvionResponse, error) {
	aviones, err := service.repository.ObtenerAviones(search.Nombre)
	if err != nil {
		return nil, err
	}

	var results []dto.AvionResponse
	for _, avion := range aviones {
		if utils.MatchesSearch(avion, search) {
			results = append(results, utils.ConvertModelToResponse(avion))
		}
	}

	return results, nil
}
