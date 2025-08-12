package main

import "fmt"

// 3.1 Lecture 변수

// 글로벌 변수는 함수 밖에서 숏컷 사용 불가능
// const name4 string = "decembaek4"

// func main() {
// 	fmt.Println("Hello, World!")

// 	var name string = "decembaek"
// 	name2 := "decembaek2"
// 	const name3 string = "decembaek3"

// 	fmt.Println(name, name2, name3, name4)
// }

// 3.2 Functions
// 함수에는 리턴값이 뭔지 타입을 정의해줘야함
// 여러 리턴값이 있다면 (int, string) 이런식으로 리턴값마다 타입을 정의해줘야함
// func plus(a int, b int, name string) (int, string) {
// 	return a + b, name
// }
// func plus(a ...int) int {
// 	var total int

// 	for _, item := range a {
// 		total += item
// 	}
// 	return total
// }

// func main() {
// 	result := plus(2, 2, 3, 4, 5, 6, 7, 8, 9, 10)
// 	fmt.Println(result)

// 	name := "decembaek!!  is my name "
// 	for index, letter := range name {
// 		fmt.Println(index, letter)
// 		fmt.Printf("%b\n", letter)
// 		fmt.Printf("%x\n", letter)
// 	}
// }

// 3.3 fmt package
// func main() {
// 	x := 31951395919541
// 	// fmt.Printf("%b\n", x)
// 	// fmt.Printf("%o\n", x)
// 	// fmt.Printf("%U\n", x)

// 	xAsBinary := fmt.Sprintf("%b\n", x)
// 	fmt.Println(x, xAsBinary)
// }

// 3.4 Slices and Arrays
// for range, for i roop
// Go lang 에서는 길이가 정해져있음. 길이를 자유롭게 늘릴려면 []안에 숫자를 넣지 않음
func main() {
	// foods := [3]string{"apple", "banana", "cherry"}
	// for _, food := range foods {
	// 	fmt.Println(food)
	// }

	// for i := 0; i < len(foods); i++ {
	// 	fmt.Println(foods[i])
	// }

	// Slices
	foods2 := []string{"apple", "banana", "cherry"}
	for i := 0; i < len(foods2); i++ {
		fmt.Println(foods2[i])
	}

	fmt.Printf("%v\n", foods2)

	foods2 = append(foods2, "orange")
	fmt.Printf("%v\n", foods2)

	foodsNew := append(foods2, "orange", "pear", "pineapple")
	fmt.Printf("%v\n", foodsNew)

}