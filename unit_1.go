package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("ingrese los catetos de un triangulo rectangulo")

	var cateto1 float64
	var cateto2 float64

	_, _ = fmt.Scanf("%f", &cateto1)
	_, _ = fmt.Scanf("%f", &cateto2)

	hipotenusa := math.Sqrt(math.Pow(cateto1, 2) + math.Pow(cateto2, 2))
	area := cateto1 * cateto2 / 2
	perimetro := cateto1 + cateto2 + hipotenusa

	fmt.Println("la hipotenusa es:", hipotenusa)
	fmt.Println("el area completa es:", area)
	fmt.Printf("El perimetro completo es: %f \n", perimetro)
	fmt.Printf("El area con dos decimales es %.2f \n", area)
	fmt.Printf("el perimetro con dos decimales es %.2f \n", perimetro)

}
