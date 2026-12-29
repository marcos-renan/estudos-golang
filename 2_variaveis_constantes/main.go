package main

import "fmt"

func main() {

	//FORMAS DE DECLARAR VARIAVEIS

	//iniciando valor com var
	var name1 string
	name1 = "Marcos"

	fmt.Print(name1)

	//usando atribuição direta
	var name2 string = " Renan"

	fmt.Println(name2)

	//usando inferencia de tipos
	var name3 = "marcos"

	fmt.Println(name3)
}
