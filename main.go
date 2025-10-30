package main
import "fmt"


func main(){
	fmt.Println("dfdf")
	w()
	q()
}

func sum(){
	var a, b int
	fmt.Print("Введите превое число")
	fmt.Scanln(&a)
	fmt.Print("Введите второе число")
	fmt.Scanln(&b)
	fmt.Println("Сумма чисел равна", a+b)
}

func q(){
	fmt.Println("hello")
}

func w(){
	fmt.Println("world")
}