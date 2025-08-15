package person

import "fmt"

type Person struct {
	name string
	age int
}

// Struct Method 인데 값을 포인터로 같은 메모리 주소를 참조하게 함
func (p *Person) SetDetails(name string, age int) {
	p.name = name
	p.age = age
	fmt.Println("SetDetails", p)
}

// 간단한 값은 복사해서 받기 * 없이 메모리 없이 진행하면 복사본임
func (p Person) Name() string {
	return p.name
}