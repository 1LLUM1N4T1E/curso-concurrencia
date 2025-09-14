package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
    //"github.com/1LLUM1N4T1E/curso-concurrencia/matematicas"
)

func main() {

    fmt.Println("¡Hola, Mundo Concurrente!")
    mensaje := "Este es el taller 0"
    imprimirMensaje(mensaje)

    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Por favor, ingresa un numero para calcular su doble: ")
    entrada, _ := reader.ReadString('\n')
    entrada = strings.TrimSpace(entrada)
    numero, err := strconv.Atoi(entrada)

    if err != nil {
        fmt.Println("Error: Debes ingresar un numero valido.", err)
        return
    }

//numero := 7
    resultado := calcularDoble(numero)
    fmt.Printf("El doble de %d es %d\n", numero, resultado)

    resultadoTriple := matematicas.CalcularTriple(numero)
    fmt.Printf("El triple de %d es %d\n", numero, resultadoTriple)

    fmt.Println("Contando hasta 3:")
    for i := 1; i <= 3; i++ {
    fmt.Printf("Número %d\n", i) 
    }    
}

func imprimirMensaje(texto string) {
    fmt.Println("Mensaje de la función:", texto)
}

func calcularDoble(num int) int {
    return num * 2
}