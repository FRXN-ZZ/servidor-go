package main

import (
	"fmt"
	"net/http"
)

func manejadorRaiz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hola, mundo desde Go!")
}

func manejadorBye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Cierre de sesión exitoso. ¡Hasta pronto!")
}

func main() {
	http.HandleFunc("/", manejadorRaiz)
	http.HandleFunc("/bye", manejadorBye)

	fmt.Println("Servidor escuchando en el puerto 8080...")

	http.ListenAndServe(":8080", nil)
}