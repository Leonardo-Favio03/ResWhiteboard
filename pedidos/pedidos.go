package pedidos

import (
	"ResWhiteboard/catalogo"
	"ResWhiteboard/usuarios"
	"errors"
)

// ItemOrden vincula un producto (con sus adicionales) y la cantidad solicitada.
type ItemOrden struct {
	producto catalogo.Producto
	cantidad int
}

// NewItemOrden valida que la cantidad solicitada sea al menos 1.
func NewItemOrden(prod catalogo.Producto, cantidad int) (*ItemOrden, error) {
	if cantidad <= 0 {
		return nil, errors.New("la cantidad del ítem debe ser mayor a cero")
	}
	return &ItemOrden{producto: prod, cantidad: cantidad}, nil
}

// Subtotal calcula el costo de la línea multiplicando el precio con adicionales por la cantidad.
func (i ItemOrden) Subtotal() float64 {
	return i.producto.CalcularPrecioTotal() * float64(i.cantidad)
}

// Orden agrupa los ítems pedidos y registra qué empleado tomó la orden.
type Orden struct {
	id     int
	cajero *usuarios.Empleado
	items  []ItemOrden // Slice: mantiene el orden cronológico en que se digita el pedido
	pagada bool
}

// NewOrden inicializa un pedido asociando obligatoriamente un cajero responsable.
func NewOrden(id int, cajero *usuarios.Empleado) (*Orden, error) {
	if cajero == nil {
		return nil, errors.New("toda orden debe estar asociada a un empleado válido")
	}
	return &Orden{
		id:     id,
		cajero: cajero,
		items:  make([]ItemOrden, 0),
		pagada: false,
	}, nil
}

func (o Orden) ID() int        { return o.id }
func (o Orden) Pagada() bool   { return o.pagada }
func (o Orden) Cajero() string { return o.cajero.Nombre() }

// AgregarItem añade una línea al pedido siempre que la orden siga abierta.
func (o *Orden) AgregarItem(item ItemOrden) error {
	if o.pagada {
		return errors.New("no se pueden agregar productos a una orden ya pagada")
	}
	o.items = append(o.items, item)
	return nil
}

// CalcularTotal recorre el slice de ítems consolidando el valor final a cobrar.
// Se usa receptor de valor porque la lectura del total no modifica el estado de la orden.
func (o Orden) CalcularTotal() float64 {
	var total float64
	for _, item := range o.items {
		total += item.Subtotal()
	}
	return total
}

// MarcarPagada cierra la orden para evitar modificaciones posteriores.
func (o *Orden) MarcarPagada() {
	o.pagada = true
}
