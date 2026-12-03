package main

import (
	"fmt"

	"lab5PP/book"
	"lab5PP/person"
	"lab5PP/shape"
)

func main() {
	fmt.Println("Задание 1-2: Person")
	p := person.Person{Name: "актер", Age: 15}
	p.Info()

	p.Birthday()
	fmt.Println("После дня рождения:")
	p.Info()
	fmt.Println()

	fmt.Println("Задание 3: Circle")
	c := shape.Circle{Radius: 4}
	fmt.Printf("Круг с радиусом %.2f, площадь = %.2f\n", c.Radius, c.Area())
	fmt.Println()

	fmt.Println("Задание 4-5: Интерфейс Shape")
	shapes := []shape.Shape{
		shape.Rectangle{Width: 6, Height: 7},
		shape.Circle{Radius: 6},
		shape.Rectangle{Width: 6, Height: 9},
	}
	shape.PrintAreas(shapes)
	fmt.Println()

	fmt.Println("Задание 6: Интерфейс Stringer")
	b := book.Book{
		Title:  "Нарутооооооооо",
		Author: "Кишимото",
		Year:   1999,
	}
	fmt.Println(b)
	fmt.Printf("Книга: %v\n", b)
}
