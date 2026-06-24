package dto

type Categoria struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

type ProductoRequest struct {
	Nombre      string    `json:"nombre" binding:"required"`
	Descripcion string    `json:"descripcion"`
	Precio      float64   `json:"precio" binding:"required, gte=0"`
	Categoria   Categoria `json:"categoria" binding:"required"`
}

type ProductoResponse struct {
	ID          string    `json:"id"`
	Nombre      string    `json:"nombre"`
	Descripcion string    `json:"descripcion"`
	Precio      float64   `json:"precio"`
	Categoria   Categoria `json:"categoria"`
}
