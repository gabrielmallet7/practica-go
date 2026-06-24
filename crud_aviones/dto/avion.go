package dto

type AvionRequest struct {
	Nombre            string `json:"nombre" binding:"required"`
	Modelo            string `json:"modelo" binding:"required"`
	CantidadPasajeros int    `json:"cantidad_pasajeros" binding:"required,min=1"`
}

type AvionResponse struct {
	ID                string `json:"id"`
	Nombre            string `json:"nombre"`
	Modelo            string `json:"modelo"`
	CantidadPasajeros int    `json:"cantidad_pasajeros"`
}

type SearchRequest struct {
	Nombre       string `form:"nombre"`
	Modelo       string `form:"modelo"`
	MinPasajeros int    `form:"min_pasajeros"`
}
