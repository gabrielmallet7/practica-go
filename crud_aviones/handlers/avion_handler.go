package handlers

import (
	"crud_aviones/dto"
	"crud_aviones/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AvionHandler struct {
	service services.AvionInterface
}

func NewAvionHandler(service services.AvionInterface) *AvionHandler {
	return &AvionHandler{
		service: service,
	}
}

func (handler *AvionHandler) CreateAvion(c *gin.Context) {
	var request dto.AvionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	avion, err := handler.service.CreateAvion(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, avion)
}

func (handler *AvionHandler) GetAvionByID(c *gin.Context) {
	id := c.Param("id")

	avion, err := handler.service.GetAvionByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, avion)
}

func (handler *AvionHandler) UpdateAvion(c *gin.Context) {
	id := c.Param("id")

	var request dto.AvionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	avion, err := handler.service.UpdateAvion(id, request)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, avion)
}

func (handler *AvionHandler) DeleteAvion(c *gin.Context) {
	id := c.Param("id")

	err := handler.service.DeleteAvion(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Avión eliminado correctamente"})
}

func (handler *AvionHandler) SearchAviones(c *gin.Context) {
	var search dto.SearchRequest

	search.Nombre = c.Query("nombre")
	search.Modelo = c.Query("modelo")

	if minPasajerosStr := c.Query("min_pasajeros"); minPasajerosStr != "" {
		if minPasajeros, err := strconv.Atoi(minPasajerosStr); err == nil {
			search.MinPasajeros = minPasajeros
		}
	}

	aviones, err := handler.service.SearchAviones(search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, aviones)
}
