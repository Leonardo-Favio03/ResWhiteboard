package main

import (
	"ResWhiteboard/catalogo"
	"ResWhiteboard/finanzas"
	"ResWhiteboard/pedidos"
	"ResWhiteboard/usuarios"
	"fmt"
	"log"
)

func main() {
	fmt.Println("=== SISTEMA POS MÓVIL Y CUADRE DE CAJA (GO POO) ===")

	// 1. Crear empleado y validar acceso (Encapsulación y Constructores)
	cajero, err := usuarios.NewEmpleado(1, "Carlos Pérez", "122026")
	if err != nil {
		log.Fatal(err)
	}
	if !cajero.ValidarAcceso("122026") {
		log.Fatal("PIN incorrecto")
	}
	fmt.Printf("[OK] Cajero autenticado: %s\n", cajero.Nombre())

	// 2. Configurar menú y productos con adicionales (Maps y Slices)
	menu := catalogo.NewMenu()
	combo1, _ := catalogo.NewProducto(101, "Combo KFC Clásico", 6.50)
	papasGrandes, _ := catalogo.NewAdicional(1, "Agrandar Papas", 1.50)
	combo1.AgregarAdicional(*papasGrandes) // Total ítem = $8.00

	bebida, _ := catalogo.NewProducto(102, "Pepsi 500ml", 1.50)

	_ = menu.RegistrarProducto(combo1)
	_ = menu.RegistrarProducto(bebida)

	// 3. Crear Orden #1 y agregar ítems (Composición y Cálculo)
	orden1, err := pedidos.NewOrden(1001, cajero)
	if err != nil {
		log.Fatal(err)
	}

	prodMenu1, _ := menu.BuscarProducto(101)
	item1, _ := pedidos.NewItemOrden(*prodMenu1, 1) // $8.00
	_ = orden1.AgregarItem(*item1)

	prodMenu2, _ := menu.BuscarProducto(102)
	item2, _ := pedidos.NewItemOrden(*prodMenu2, 2) // $3.00
	_ = orden1.AgregarItem(*item2)

	totalOrden1 := orden1.CalcularTotal() // Total = $11.00
	fmt.Printf("[OK] Orden #%d tomada por %s | Total a cobrar: $%.2f\n", orden1.ID(), orden1.Cajero(), totalOrden1)

	// 4. Cobro Polimórfico (Pago Mixto: $6.00 en Efectivo + $5.00 por Transferencia)
	caja := finanzas.NewCajaDiaria()
	pagoEfec, _ := finanzas.NewPagoEfectivo(6.00)
	pagoTransf, _ := finanzas.NewPagoTransferencia(5.00, "COMP-98765")

	// Slice de interfaz MetodoPago demostrando polimorfismo
	pagosMixtos := []finanzas.MetodoPago{pagoEfec, pagoTransf}

	if err := caja.ProcesarPagosOrden(totalOrden1, pagosMixtos); err != nil {
		log.Fatalf("Error al procesar pago: %v", err)
	}
	orden1.MarcarPagada()

	// 5. Demostración de Manejo de Errores (Intentar pagar un monto incorrecto)
	pagoIncompleto, _ := finanzas.NewPagoEfectivo(2.00)
	errDescuadre := caja.ProcesarPagosOrden(10.00, []finanzas.MetodoPago{pagoIncompleto})
	if errDescuadre != nil {
		fmt.Printf("[VALIDACIÓN EXITOSA] Error controlado capturado: %v\n", errDescuadre)
	}

	// 6. Reporte de Cuadre Final Separado
	efec, transf := caja.ObtenerCuadre()
	fmt.Printf("\n=== CUADRE DE CAJA DIARIO ===\nEfectivo en gaveta: $%.2f\nTransferencias banco: $%.2f\n", efec, transf)
}
