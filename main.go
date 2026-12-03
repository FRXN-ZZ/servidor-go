package main

import (
	"fmt"
	"net/http"
)

// Función que maneja la ruta raíz "/"
func manejadorRaiz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hola, mundo desde Go!")
}

// Función que maneja la ruta "/bye"
func manejadorBye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Cierre de sesión exitoso. ¡Hasta pronto!")
}

func main() {
	// Asociamos cada ruta con su función
	http.HandleFunc("/", manejadorRaiz)
	http.HandleFunc("/bye", manejadorBye)

	fmt.Println("Servidor escuchando en el puerto 8080...")

	// Iniciamos el servidor en el puerto 8080
	http.ListenAndServe(":8080", nil)
}