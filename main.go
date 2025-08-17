package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	_ "github.com/denisenkom/go-mssqldb"
)

var db *sql.DB

const cantSucursales = 12
const cantCategorias = 6
const cantUnidadesMedida = 3 //No mover
const cantMetodosPago = 3    //No mover
const cantLineasProduccion = 14
const cantProveedores = 34
const cantProductos = 30
const cantClientes = 1000
const cantVendedores = 100
const cantCompras = 20000
const cantDetalleCompras = cantCompras
const cantInventario = cantProductos
const cantVentas = 20000
const cantDetalleVentas = cantVentas

func main() {
	// Semillas para generación aleatoria
	gofakeit.Seed(time.Now().UnixNano())
	rand.Seed(time.Now().UnixNano())

	// Conexión a SQL Server
	connString := "server=localhost;user id=sa;password=Mispadres12@;database=GestionProductos;encrypt=disable"
	var err error
	db, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

	resetDatabase()
	// Inserción de datos
	insertSucursales(cantSucursales)
	insertCategorias(cantCategorias)
	insertUnidadesMedida()
	insertMetodosPago()
	insertLineasProduccion(cantLineasProduccion)
	insertProveedores(cantProveedores)
	insertProductos(cantProductos)
	insertClientes(cantClientes)
	insertVendedores(cantVendedores)
	insertCompras(cantCompras)
	insertDetalleCompras(cantDetalleCompras)
	insertInventario(cantInventario)
	insertVentas(cantVentas)
	insertDetalleVenta(cantDetalleVentas)

	fmt.Println("¡Datos insertados correctamente!")
}

func resetDatabase() {
	disableConstraints()
	clearDatabase()
	//resetAllIdentities()
	enableConstraints()
}

func resetIdentity(tableName string, reseedValue int) error {
	_, err := db.Exec(fmt.Sprintf("DBCC CHECKIDENT ('%s', RESEED, %d)", tableName, reseedValue))
	if err != nil {
		log.Printf("Error reiniciando identity de tabla %s: %v", tableName, err)
		return err
	}
	log.Printf("Identity de la tabla %s reiniciado a %d", tableName, reseedValue)
	return nil
}
func resetAllIdentities() {
	tables := []string{
		"Unidades_Medida",
		"Metodos_Pago",
		"Lineas_Produccion",
		"Proveedores",
		"Productos",
		"Clientes",
		"Vendedores",
		"Compras",
		"Detalle_Compra",
		"Ventas",
		"Detalle_Venta",
		"Inventario",
	}

	for _, table := range tables {
		err := resetIdentity(table, 0) // Resetea para que el próximo ID sea 1
		if err != nil {
			log.Printf("No se pudo reiniciar identity de %s", table)
		}
	}
}

func clearDatabase() {
	tables := []string{
		"Detalle_Venta",
		"Ventas",
		"Inventario",
		"Detalle_Compra",
		"Compras",
		"Productos",
		"Metodos_Pago",
		"Unidades_Medida",
		"Lineas_Produccion",
		"Categorias",
		"Proveedores",
		"Clientes",
		"Vendedores",
		"Sucursales",
	}

	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s", table))
		if err != nil {
			log.Printf("Error al limpiar tabla %s: %v\n", table, err)
		} else {
			log.Printf("Tabla %s limpiada correctamente.\n", table)
		}
	}
}

func disableConstraints() {
	tables := []string{
		"Detalle_Venta", "Ventas", "Inventario", "Detalle_Compra", "Compras",
		"Productos", "Metodos_Pago", "Unidades_Medida", "Lineas_Produccion", "Categorias",
		"Proveedores", "Clientes", "Vendedores", "Sucursales",
	}
	for _, t := range tables {
		db.Exec(fmt.Sprintf("ALTER TABLE %s NOCHECK CONSTRAINT ALL", t))
	}
}

func enableConstraints() {
	tables := []string{
		"Detalle_Venta", "Ventas", "Inventario", "Detalle_Compra", "Compras",
		"Productos", "Metodos_Pago", "Unidades_Medida", "Lineas_Produccion", "Categorias",
		"Proveedores", "Clientes", "Vendedores", "Sucursales",
	}
	for _, t := range tables {
		db.Exec(fmt.Sprintf("ALTER TABLE %s WITH CHECK CHECK CONSTRAINT ALL", t))
	}
}

func insertSucursales(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec("INSERT INTO Sucursales (ID_Sucursal, Nombre, Direccion) VALUES (@ID_Sucursal, @Nombre, @Direccion)", sql.Named("ID_Sucursal", i), sql.Named("Nombre", gofakeit.Company()), sql.Named("Direccion", gofakeit.Address().Address))
		if err != nil {
			log.Println("Error insertando sucursal:", err)
		}
	}
	fmt.Println("Sucursales insertados correctamente!")
}

func insertCategorias(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec("INSERT INTO Categorias (ID_Categoria, Nombre) VALUES (@ID_Categoria, @Nombre)", sql.Named("ID_Categoria", i), sql.Named("Nombre", gofakeit.ProductCategory()))
		if err != nil {
			log.Println("Error insertando categoría:", err)
		}
	}
	fmt.Println("Categorias insertados correctamente!")
}
func insertUnidadesMedida() {
	unidades := [cantUnidadesMedida]string{"Kilogramos", "Litros", "Unidades"}
	for i := 1; i <= cantUnidadesMedida; i++ {
		_, err := db.Exec("INSERT INTO Unidades_Medida (ID_Unidad, Unidad) VALUES (@id, @unidad)",
			sql.Named("id", i),
			sql.Named("unidad", unidades[i-1]))
		if err != nil {
			log.Println("Error insertando unidad de medida:", err)
		}
	}
	fmt.Println("Unidades de medida insertadas correctamente!")
}

func insertMetodosPago() {
	metodos := [cantMetodosPago]string{"Efectivo", "Tarjeta", "Transferencia"}
	for i := 1; i <= cantMetodosPago; i++ {
		_, err := db.Exec("INSERT INTO Metodos_Pago (ID_Pago, Metodo) VALUES (@id, @metodo)",
			sql.Named("id", i),
			sql.Named("metodo", metodos[i-1]))
		if err != nil {
			log.Println("Error insertando método de pago:", err)
		}
	}
	fmt.Println("Métodos de pago insertados correctamente!")
}

func insertLineasProduccion(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec("INSERT INTO Lineas_Produccion (ID_Linea, Nombre) VALUES (@id, @nombre)",
			sql.Named("id", i),
			sql.Named("nombre", fmt.Sprintf("Línea %d", i)))
		if err != nil {
			log.Println("Error insertando línea de producción:", err)
		}
	}
	fmt.Println("Líneas de producción insertadas correctamente!")
}

func insertProveedores(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec("INSERT INTO Proveedores (ID_Proveedor, Nombre, Email, Telefono, Direccion) VALUES (@id, @nombre, @email, @telefono, @direccion)",
			sql.Named("id", i),
			sql.Named("nombre", gofakeit.Company()),
			sql.Named("email", gofakeit.Email()),
			sql.Named("telefono", gofakeit.Phone()),
			sql.Named("direccion", gofakeit.Address().Address))
		if err != nil {
			log.Println("Error insertando proveedor:", err)
		}
	}
	fmt.Println("Proveedores insertados correctamente!")
}

func insertProductos(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec(`INSERT INTO Productos 
			(ID_Producto, Nombre_Producto, Aleacion, Precio_Base, Stock, ID_Categoria, ID_Unidad, ID_Linea, ID_Proveedor) 
			VALUES (@id, @nombre, @aleacion, @precio, @stock, @categoria, @unidad, @linea, @proveedor)`,
			sql.Named("id", i),
			sql.Named("nombre", gofakeit.ProductName()),
			sql.Named("aleacion", gofakeit.ProductMaterial()),
			sql.Named("precio", gofakeit.Price(10, 1000)),
			sql.Named("stock", gofakeit.Number(0, 200)),
			sql.Named("categoria", gofakeit.Number(1, cantCategorias)),
			sql.Named("unidad", gofakeit.Number(1, cantUnidadesMedida)),
			sql.Named("linea", gofakeit.Number(1, cantLineasProduccion)),
			sql.Named("proveedor", gofakeit.Number(1, cantProveedores)),
		)
		if err != nil {
			log.Println("Error insertando producto:", err)
		}
	}
	fmt.Println("Productos insertados correctamente!")
}

func insertClientes(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec(`INSERT INTO Clientes (ID_Cliente, Nombre, Email, Telefono, Direccion, ID_Sucursal)
			VALUES (@id, @nombre, @email, @telefono, @direccion, @sucursal)`,
			sql.Named("id", i),
			sql.Named("nombre", gofakeit.Name()),
			sql.Named("email", gofakeit.Email()),
			sql.Named("telefono", gofakeit.Phone()),
			sql.Named("direccion", gofakeit.Address().Address),
			sql.Named("sucursal", gofakeit.Number(1, cantSucursales)),
		)
		if err != nil {
			log.Println("Error insertando cliente:", err)
		}
	}
	fmt.Println("Clientes insertados correctamente!")
}

func insertVendedores(n int) {
	for i := 1; i <= n; i++ {
		_, err := db.Exec(`INSERT INTO Vendedores (ID_Vendedor, Nombre, Email, Zona_Venta, ID_Sucursal)
			VALUES (@id, @nombre, @email, @zona, @sucursal)`,
			sql.Named("id", i),
			sql.Named("nombre", gofakeit.Name()),
			sql.Named("email", gofakeit.Email()),
			sql.Named("zona", gofakeit.City()),
			sql.Named("sucursal", gofakeit.Number(1, cantSucursales)),
		)
		if err != nil {
			log.Println("Error insertando vendedor:", err)
		}
	}
	fmt.Println("Vendedores insertados correctamente!")
}

func insertCompras(n int) {
	for i := 1; i <= n; i++ {
		fecha := gofakeit.DateRange(time.Now().AddDate(-1, 0, 0), time.Now())
		_, err := db.Exec(`INSERT INTO Compras (ID_Compra, Fecha_Compra, Total)
			VALUES (@id, @fecha, @total)`,
			sql.Named("id", i),
			sql.Named("fecha", fecha.Format("2006-01-02")),
			sql.Named("total", 0.0),
		)
		if err != nil {
			log.Println("Error insertando compra:", err)
		}
	}
	fmt.Println("Compras insertadas correctamente!")
}

func insertDetalleCompras(n int) {
	for i := 1; i <= n; i++ {
		idCompra := gofakeit.Number(1, cantCompras)
		idProducto := gofakeit.Number(1, cantProductos)
		cantidad := gofakeit.Number(1, 100)
		precio := gofakeit.Price(10, 1000)
		subtotal := float64(cantidad) * precio

		_, err := db.Exec(`INSERT INTO Detalle_Compra (ID_Detalle, ID_Compra, ID_Producto, Cantidad, Precio, Subtotal)
			VALUES (@id, @compra, @producto, @cantidad, @precio, @subtotal)`,
			sql.Named("id", i),
			sql.Named("compra", idCompra),
			sql.Named("producto", idProducto),
			sql.Named("cantidad", cantidad),
			sql.Named("precio", precio),
			sql.Named("subtotal", subtotal),
		)
		if err != nil {
			log.Println("Error insertando detalle de compra:", err)
		}

		_, err = db.Exec(`UPDATE Compras SET Total = Total + @subtotal WHERE ID_Compra = @id`,
			sql.Named("subtotal", subtotal),
			sql.Named("id", idCompra),
		)
		if err != nil {
			log.Println("Error actualizando total de compra:", err)
		}
	}
	fmt.Println("Detalles de compras insertados correctamente!")
}

func insertVentas(n int) {
	for i := 1; i <= n; i++ {
		fecha := gofakeit.DateRange(time.Now().AddDate(-1, 0, 0), time.Now())
		_, err := db.Exec("INSERT INTO Ventas (ID_Venta, Fecha_Venta, ID_Cliente, ID_Vendedor, ID_Pago, Total_Venta) VALUES (@id, @fecha, @cliente, @vendedor, @pago, @total)",
			sql.Named("id", i),
			sql.Named("fecha", fecha.Format("2006-01-02")),
			sql.Named("cliente", gofakeit.Number(1, cantClientes)),
			sql.Named("vendedor", gofakeit.Number(1, cantVendedores)),
			sql.Named("pago", gofakeit.Number(1, cantMetodosPago)),
			sql.Named("total", gofakeit.Price(100, 5000)),
		)
		if err != nil {
			log.Println("Error insertando venta:", err)
		}
	}
	fmt.Println("Ventas insertadas correctamente!")
}

func insertDetalleVenta(n int) {
	for i := 1; i <= n; i++ {
		idVenta := gofakeit.Number(1, cantVentas)
		idProducto := gofakeit.Number(1, cantProductos)
		cantidad := gofakeit.Number(1, 100)
		precio := gofakeit.Price(10, 500)
		subtotal := float64(cantidad) * precio
		_, err := db.Exec("INSERT INTO Detalle_Venta (ID_Detalle, ID_Venta, ID_Producto, Cantidad, Precio_Unitario, Subtotal) VALUES (@id, @venta, @producto, @cantidad, @precio, @subtotal)",
			sql.Named("id", i),
			sql.Named("venta", idVenta),
			sql.Named("producto", idProducto),
			sql.Named("cantidad", cantidad),
			sql.Named("precio", precio),
			sql.Named("subtotal", subtotal),
		)
		if err != nil {
			log.Println("Error insertando detalle de venta:", err)
		}
	}
	fmt.Println("Detalles de ventas insertados correctamente!")
}

func insertInventario(n int) {
	tipos := []string{"Entrada", "Salida", "Ajuste"}
	for i := 1; i <= n; i++ {
		fecha := gofakeit.DateRange(time.Now().AddDate(-1, 0, 0), time.Now())
		_, err := db.Exec("INSERT INTO Inventario (ID_Movimiento, ID_Producto, Fecha, Tipo, Cantidad, Descripcion) VALUES (@id, @producto, @fecha, @tipo, @cantidad, @descripcion)",
			sql.Named("id", i),
			sql.Named("producto", gofakeit.Number(1, cantProductos)),
			sql.Named("fecha", fecha.Format("2006-01-02")),
			sql.Named("tipo", tipos[rand.Intn(len(tipos))]),
			sql.Named("cantidad", gofakeit.Number(1, 100)),
			sql.Named("descripcion", gofakeit.Sentence(10)),
		)
		if err != nil {
			log.Println("Error insertando movimiento de inventario:", err)
		}
	}
	fmt.Println("Movimientos de inventario insertados correctamente!")
}
