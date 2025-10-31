package main
import "fmt"
import "os"
import "time"


func main(){
	fmt.Println("dfdf")
	a()
	c()
	b()
	delete()
	// w()
	// q()
}



func a(){
	file, err := os.Create("main.py")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	fmt.Println(("файл открыт"))
}

func b() {
	time.Sleep(2 * time.Second)
	err := os.Rename("main.py", "backend/main.py")
	if err != nil {
		panic(err)
	}
	fmt.Println("файл удлаен")
}

func c(){
	err := os.Mkdir("backend", os.ModePerm)
	if err != nil {
		panic(err)
	}
	fmt.Println("папка создана")
}

func delete(){
	err := os.RemoveAll("backend")
	if err != nil {
		panic(err)
	}
	fmt.Println("папка с файлом удалена")
}


// func sum(){
// 	var a, b int
// 	fmt.Print("Введите превое число")
// 	fmt.Scanln(&a)
// 	fmt.Print("Введите второе число")
// 	fmt.Scanln(&b)
// 	fmt.Println("Сумма чисел равна", a+b)
// }

// func q(){
// 	fmt.Println("hello")
// }

// func w(){
// 	fmt.Println("world")
// }

