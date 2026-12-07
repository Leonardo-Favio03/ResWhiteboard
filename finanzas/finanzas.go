package finanzas

import "errors"

// MetodoPago es la interfaz que abstrae cualquier canal de cobro en el local.
// Permite procesar pagos mixtos de forma polimórfica sin acoplar la caja a un solo medio.
type MetodoPago interface {
	Monto() float64
	Canal() string
	Validar() error
}

// PagoEfectivo es la primera implementación de MetodoPago (dinero físico en gaveta).
type PagoEfectivo struct {
	monto float64
}

func NewPagoEfectivo(monto float64) (*PagoEfectivo, error) {
	if monto <= 0 {
		return nil, errors.New("el monto en efectivo debe ser mayor a cero")
	}
	return &PagoEfectivo{monto: monto}, nil
}

func (pe PagoEfectivo) Monto() float64 { return pe.monto }
func (pe PagoEfectivo) Canal() string  { return "EFECTIVO" }
func (pe PagoEfectivo) Validar() error {
	if pe.monto <= 0 {
		return errors.New("monto en efectivo inválido")
	}
	return nil
}

// PagoTransferencia es la segunda implementación de MetodoPago (comprobante bancario).
type PagoTransferencia struct {
	monto      float64
	referencia string
}

func NewPagoTransferencia(monto float64, referencia string) (*PagoTransferencia, error) {
	if monto <= 0 {
		return nil, errors.New("el monto de transferencia debe ser mayor a cero")
	}
	if referencia == "" {
		return nil, errors.New("toda transferencia requiere número de comprobante")
	}
	return &PagoTransferencia{monto: monto, referencia: referencia}, nil
}

func (pt PagoTransferencia) Monto() float64 { return pt.monto }
func (pt PagoTransferencia) Canal() string  { return "TRANSFERENCIA" }
func (pt PagoTransferencia) Validar() error {
	if pt.referencia == "" {
		return errors.New("falta referencia bancaria")
	}
	return nil
}

// CajaDiaria consolida los ingresos separando estrictamente efectivo y transferencias.
type CajaDiaria struct {
	totalEfectivo      float64
	totalTransferencia float64
}

func NewCajaDiaria() *CajaDiaria {
	return &CajaDiaria{}
}

// ProcesarPagosOrden recibe un slice polimórfico de MetodoPago (soporta pagos mixtos).
// Verifica que cada pago sea válido y que la suma cubra exactamente el total de la orden.
func (c *CajaDiaria) ProcesarPagosOrden(totalOrden float64, pagos []MetodoPago) error {
	if len(pagos) == 0 {
		return errors.New("debe registrar al menos un método de pago")
	}

	var sumaPagos float64
	for _, pago := range pagos {
		if err := pago.Validar(); err != nil {
			return err
		}
		sumaPagos += pago.Monto()
	}

	if sumaPagos != totalOrden {
		return errors.New("descuadre: la suma de los pagos no coincide con el total de la orden")
	}

	// Clasificación polimórfica según el canal reportado por cada implementación
	for _, pago := range pagos {
		if pago.Canal() == "EFECTIVO" {
			c.totalEfectivo += pago.Monto()
		} else if pago.Canal() == "TRANSFERENCIA" {
			c.totalTransferencia += pago.Monto()
		}
	}
	return nil
}

// ObtenerCuadre retorna los dos totales acumulados de forma independiente.
func (c CajaDiaria) ObtenerCuadre() (float64, float64) {
	return c.totalEfectivo, c.totalTransferencia
}
