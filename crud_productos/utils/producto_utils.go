package utils

import (
	"crud_productos/dto"
	"crud_productos/model"
)

func ConvertModelToResponseCategoria(categoria model.Categoria) dto.Categoria {
	return dto.Categoria{
		ID:          categoria.ID,
		Nombre:      categoria.Nombre,
		Descripcion: categoria.Descripcion,
	}
}

func ConvertModelToResponseProducto(producto model.Producto) dto.ProductoResponse {
	return dto.ProductoResponse{
		ID:          producto.ID.Hex(),
		Nombre:      producto.Nombre,
		Descripcion: producto.Descripcion,
		Precio:      producto.Precio,
		Categoria:   ConvertModelToResponseCategoria(producto.Categoria),
	}
}

func ConvertRequestToModelCategoria(request dto.Categoria) model.Categoria {
	return model.Categoria{
		ID:          request.ID,
		Nombre:      request.Nombre,
		Descripcion: request.Descripcion,
	}
}

func ConvertRequestToModelProducto(request dto.ProductoRequest) model.Producto {
	return model.Producto{
		Nombre:      request.Nombre,
		Descripcion: request.Descripcion,
		Precio:      request.Precio,
		Categoria:   ConvertRequestToModelCategoria(request.Categoria),
	}
}
