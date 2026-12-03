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

	fmt.Println("Servidor escuchando en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}