package catalogo

import "errors"

// Adicional representa un modificador con costo extra(patacones o huevo extra)
type Adicional struct {
	id     int
	nombre string
	precio float64
}

// NewAdicional construye un adicional y valida que el precio no sea negativo
func NewAdicional(id int, nombre string, precio float64) (*Adicional, error) {
	if precio < 0 {
		return nil, errors.New("el precio no puede ser negativo")
	}
	return &Adicional{id: id, nombre: nombre, precio: precio}, nil
}

func (a Adicional) Nombre() string  { return a.nombre }
func (a Adicional) Precio() float64 { return a.precio }

// Producto representa un plato base al que se le puede añadir adicionales
type Producto struct {
	id         int
	nombre     string
	precioBase float64
	// Slice usado para importar el orden en que el cajero agrega los extras
	adicionales []Adicional
}

func NewProducto(id int, nombre string, precioBase float64) (*Producto, error) {
	if nombre == "" {
		return nil, errors.New("el nombre del producto es obligatorio")
	}
	if precioBase <= 0 {
		return nil, errors.New("el precio debe ser mayor a cero")
	}
	return &Producto{
		id:          id,
		nombre:      nombre,
		precioBase:  precioBase,
		adicionales: make([]Adicional, 0),
	}, nil
}

func (p Producto) ID() int             { return p.id }
func (p Producto) Nombre() string      { return p.nombre }
func (p Producto) PrecioBase() float64 { return p.precioBase }

func (p *Producto) SetPrecioBase(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return errors.New("el precio debe ser mayor a cero")
	}
	p.precioBase = nuevoPrecio
	return nil
}

// AgregarAdicional añade un modificador al producto usando un receptor puntero para mutar el slice
func (p *Producto) AgregarAdicional(ad Adicional) {
	p.adicionales = append(p.adicionales, ad)
}

// CalcularPrecioTotal suma el valor base del plato mas los adicionales
func (p Producto) CalcularPrecioTotal() float64 {
	total := p.precioBase
	for _, ad := range p.adicionales {
		total += ad.Precio()
	}
	return total
}

// Menu gestiona el catalogo usando un map para busquedas instantaneas por ID
type Menu struct {
	productos map[int]*Producto
}

// NewMenu inicializa el mapa del catálogo.
func NewMenu() *Menu {
	return &Menu{
		productos: make(map[int]*Producto),
	}
}

// RegistrarProducto guarda un producto en el mapa, verificando que el ID no esté duplicado.
func (m *Menu) RegistrarProducto(p *Producto) error {
	if _, existe := m.productos[p.ID()]; existe {
		return errors.New("ya existe un producto con ese ID en el menú")
	}
	m.productos[p.ID()] = p
	return nil
}

// BuscarProducto recupera un producto por su clave ID en el mapa.
func (m Menu) BuscarProducto(id int) (*Producto, error) {
	prod, existe := m.productos[id]
	if !existe {
		return nil, errors.New("producto no encontrado en el catálogo")
	}
	return prod, nil
}
