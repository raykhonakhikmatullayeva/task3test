package main

import (
	"flag"
	"fmt"
	"task3test/internal"
)

func main() {
	cardFlag := flag.String("card", "", "номер карты")
	flag.Parse()

	number, err := internal.Normalize(*cardFlag)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Println("Нормализованный номер:", number)
	fmt.Println("Длина:", len(number))
	fmt.Println("Карта:", internal.Mask(number))
}
