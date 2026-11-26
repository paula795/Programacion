package main

import "fmt"

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d, Nombre: %s, Precio: %.2f, Cantidad: %d", p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return e.ProductoBase.MostrarInfo() + fmt.Sprintf(", Garantia: %d meses", e.GarantiaMeses)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return a.ProductoBase.MostrarInfo() + ", Fecha de expiracion: " + a.FechaExpiracion
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{ProductoBase{id, nombre, precio, cantidad}, garantia}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{ProductoBase{id, nombre, precio, cantidad}, fechaExp}
}

type Inventario struct {
	Productos []InformacionProducto
}

func (i *Inventario) AgregarProducto(p InformacionProducto) {
	i.Productos = append(i.Productos, p)
}

func (i Inventario) ListarProductos() {
	for _, producto := range i.Productos {
		fmt.Println(producto.MostrarInfo())
	}
}

func main() {
	var inventario Inventario

	inventario.AgregarProducto(NuevoProductoElectronico(1, "Mouse", 25, 10, 12))
	inventario.AgregarProducto(NuevoProductoElectronico(2, "Teclado", 45, 8, 12))
	inventario.AgregarProducto(NuevoProductoElectronico(3, "Monitor", 150, 5, 24))
	inventario.AgregarProducto(NuevoProductoAlimento(4, "Leche", 1.50, 20, "15/12/2026"))
	inventario.AgregarProducto(NuevoProductoAlimento(5, "Pan", 0.80, 15, "30/11/2026"))

	inventario.ListarProductos()
}
