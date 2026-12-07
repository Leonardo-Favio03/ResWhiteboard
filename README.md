# 🍔 ResWhiteboard  (Go)

Proyecto desarrollado para la asignatura de **Programación Orientada a Objetos (Go)**. Esta diseñado para personal de mostrador en locales de comida, busca facilitar y agilizar el proceso de toma de pedidos y entrega de facturas.

## 🎯 Objetivo del Proyecto
Agilizar la toma de pedidos con adicionales y automatizar el cuadre de caja diario, garantizando una separación estricta e inmutable entre los ingresos recibidos en **Efectivo** y por **Transferencia Bancaria**, asegurando la trazabilidad de cada empleado que opera el sistema.

## 🏗️ Arquitectura y Paquetes (Módulos del Sistema)
El proyecto sigue un enfoque modular basado en funciones puras y paquetes independientes en minúsculas, omitiendo estructuras (`structs`) en esta primera etapa:

* **`usuarios/`**: Gestiona el registro de empleados y la validación de identidad mediante códigos PIN.
* **`catalogo/`**: Administra los productos base del menú y los adicionales con su respectivo costo.
* **`pedidos/`**: Contiene el motor matemático para el cálculo de subtotales con adicionales y validación de pagos mixtos.
* **`finanzas/`**: Centraliza el registro histórico de transacciones y ejecuta el desglose del cuadre de caja separado por canal de pago.

## 📂 Estructura de Directorios

```text
ResWhiteboard/
├── catalogo/
│   └── catalogo.go          # Funciones de menú y precios
├── finanzas/
│   └── finanzas.go          # Funciones de control de caja
├── pedidos/
│   └── pedidos.go           # Funciones de cálculo de órdenes
├── usuarios/
│   └── usuarios.go          # Funciones de acceso y auditoría
├──.gitignore                # ignorar esto(paqute de preferencias del ide)
├── README.md                # Documentación del proyecto
├── go.mod                   # Definición del módulo único de Go
└── main.go                  # Punto de entrada y orquestación
```


## 🧠 Decisiones de Diseño (Aprendizaje Autónomo 2)

Evolución del sistema de Punto de Venta (POS) hacia la Programación Orientada a Objetos en Go, incorporando estructuras (`structs`), encapsulación, manejo explícito de errores y polimorfismo mediante interfaces.
### 1. Modelado de Entidades (`structs`)
Se transformaron las funciones procedimentales en entidades con responsabilidad única:
* **`Empleado` (`usuarios`)**: Garantiza la trazabilidad de quién opera el sistema mediante validación de PIN.
* **`Producto` y `Adicional` (`catalogo`)**: Permite componer platos base con modificadores dinámicos sin duplicar productos en el menú.
* **`Orden` e `ItemOrden` (`pedidos`)**: Separa la cabecera del pedido (quién cobra y estado de pago) de las líneas de detalle.
* **`CajaDiaria` (`finanzas`)**: Centraliza la auditoría financiera separando los canales de ingreso.

### 2. Elección de Estructuras de Datos (`slice` vs `map`)
* **Uso de `map[int]*Producto` en `Menu`**: Elegido porque el cajero busca platos por su identificador (`ID`) al momento de digitar. El mapa garantiza búsquedas en tiempo constante $O(1)$ y evita duplicidad de claves.
* **Uso de `[]ItemOrden` y `[]Adicional` (Slices)**: Elegidos porque en la toma de pedidos importa el orden secuencial en que el cliente solicita los productos y adicionales para imprimirlos o listarlos tal como fueron dictados.

### 3. Receptores de Valor vs. Receptores de Puntero
* **Receptores de Puntero (`*Orden`, `*Producto`, `*CajaDiaria`)**: Se utilizan en métodos mutadores y *setters* (`AgregarItem`, `SetPrecioBase`, `ProcesarPagosOrden`) porque modifican el estado interno del struct original en memoria y evitan copias innecesarias.
* **Receptores de Valor (`Orden`, `Empleado`)**: Se utilizan en *getters* y métodos de solo lectura (`CalcularTotal()`, `Nombre()`, `ValidarAcceso()`) garantizando inmutabilidad durante las consultas.

### 4. Encapsulación y Polimorfismo
* **Encapsulación**: Todos los atributos de los structs inician en minúscula (no exportados). El acceso se controla mediante constructores `NewX` y *setters* que validan reglas de negocio (ej. evitar precios negativos o PIN menores a 4 dígitos).
* **Interfaces y Polimorfismo**: Se definió la interfaz `MetodoPago` implementada por `PagoEfectivo` y `PagoTransferencia`. Esto permite que `ProcesarPagosOrden` reciba un slice `[]MetodoPago`, soportando pagos mixtos en una misma orden de forma polimórfica y extensible a futuros medios de pago.


## 🚀 Cómo verificar y compilar el proyecto

Asegúrate de tener instalado **Go (versión 1.21 o superior)**. Clona este repositorio y ejecuta los siguientes comandos en la raíz del proyecto:

1. **Verificar la compilación de todos los paquetes:**
   ```bash
   go build ./...
   ```
   *(Si el comando finaliza sin mostrar mensajes en consola, todos los paquetes compilan correctamente).*

2. **Ejecutar la demostración básica:**
   ```bash
   go run main.go
   ```
