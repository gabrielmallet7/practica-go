package main

import (
	"crud_aviones/database"
	"crud_aviones/handlers"
	"crud_aviones/repositories"
	"crud_aviones/services"
	"log"

	"github.com/gin-gonic/gin"
)

var (
	avionHandler *handlers.AvionHandler
	router       *gin.Engine
)

func main() {
	router = gin.Default()

	// Inicializar dependencias (DB, repos, services, handlers)
	dependencies()

	// Configurar rutas
	mappingRoutes()

	log.Println("Iniciando el servidor en http://localhost:8080 ...")
	router.Run(":8080")
}

func mappingRoutes() {
	// Rutas para aviones
	aviones := router.Group("/aviones")
	{
		aviones.POST("", avionHandler.CreateAvion)
		aviones.GET("", avionHandler.SearchAviones)
		aviones.GET("/:id", avionHandler.GetAvionByID)
		aviones.PUT("/:id", avionHandler.UpdateAvion)
		aviones.DELETE("/:id", avionHandler.DeleteAvion)
	}
}

// Construcción de dependencias (inyección manual)
func dependencies() {
	// Definición de variables con tipos de interfaces
	var databaseInstance database.DB
	var avionRepository repositories.AvionRepositoryInterface
	var avionService services.AvionInterface

	// Crear instancias concretas
	databaseInstance = database.NewMongoDB()
	avionRepository = repositories.NewAvionRepository(databaseInstance)
	avionService = services.NewAvionService(avionRepository)
	avionHandler = handlers.NewAvionHandler(avionService)
}
