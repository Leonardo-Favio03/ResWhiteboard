package usuarios

import "errors"

// Empleado creamos el personal autorizado para operar el sistema
// encapsulamos todos los campos para evitar alteraciones directas
type Empleado struct {
	id     int
	nombre string
	pin    string
}

func NewEmpleado(id int, nombre string, pin string) (*Empleado, error) {
	if id <= 0 {
		return nil, errors.New("el id del empleado debe ser mayor a 0")
	}
	if nombre == "" {
		return nil, errors.New("El nombre del empleado no puede estar vacio")
	}
	if len(pin) <= 5 {
		return nil, errors.New("el pin debe tener al menos 6 caracteres")
	}
	return &Empleado{id, nombre, pin}, nil
}

// ID retorna el identificador unico(tiene Getter estilo go sin prefijo Get)
func (e Empleado) ID() int { return e.id }

// Nombre retorna el nombre del empleado
func (e Empleado) Nombre() string { return e.nombre }

// SetPin actualiza el Pin de seguridad aplicando validacion mediante un recptor puntero
func (e *Empleado) SetPin(nuevoPin string) error {
	if len(nuevoPin) <= 5 {
		return errors.New("El pin debe tener al menos 6 caracteres")
	}
	e.pin = nuevoPin
	return nil
}

// ValidarAcceso verifica si el Pin ingresado coincide con el registrado
func (e Empleado) ValidarAcceso(pinIngresado string) bool {
	return e.pin == pinIngresado
}
