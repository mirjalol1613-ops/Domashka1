package main

import "fmt"

// func main() {
// 	var (
// 		age       int8    = 10
// 		month     int16   = 10
// 		day       int32   = 124
// 		minute    int64   = 23
// 		mom       uint8   = 32
// 		dad       uint16  = 64
// 		SchoolGPA float64 = 4.1
// 	)

// 	fmt.Printf("%T = %v\n", age, age)
// 	fmt.Printf("%T = %v\n", month, month)
// 	fmt.Printf("%T = %v\n", minute, minute)
// 	fmt.Printf("%T = %v\n", mom, mom)
// 	fmt.Printf("%T = %v\n", day, day)
// 	fmt.Printf("%T = %v\n", dad, dad)
// 	fmt.Printf("%T = %v\n", SchoolGPA, SchoolGPA)
// }

//                                 1)
// func main() {
// 	name := "mirjalol"
// 	age := 21
// 	city := "Navoiy"
// 	fact := "hetero"

// 	fmt.Println(name)
// 	fmt.Println(age)
// 	fmt.Println(city)
// 	fmt.Println(fact)

//                                   2)

//11 }
// func main() {
// 	var (
// 		number  = 42
// 		number1 = 3.14
// 	)
// 	fmt.Printf("%d\n", number)
// 	fmt.Printf("%v\n", number)
// 	fmt.Printf("%T\n", number)
// 	fmt.Printf("%f\n", number1)
// 	fmt.Printf("%.2f\n", number1)
// 	fmt.Printf(" %e\n", number1)

//                                      3)
// }
// func temperature(celsius float64) string {
// 	if celsius < 0 {
// 		return "freezing"
// 	} else if celsius > 0 && celsius <= 15 {
// 		return "cold"
// 	} else if celsius > 15 && celsius <= 25 {
// 		return "comfortable"
// 	} else if celsius > 26 && celsius <= 35 {
// 		return "warm"
// 	} else if celsius > 35 {
// 		return "hot"
// 	}

// 	return "temperature"
// }
// func main() {
// 	fmt.Println(temperature(-10))
// 	fmt.Println(temperature(0))
// 	fmt.Println(temperature(20))
// 	fmt.Println(temperature(30))
// 	fmt.Println(temperature(40))
// }

//                              4)
// func isLeapYear(year int) bool {
// 	if year%4 == 0 && year%100 != 0 {
// 		return true
// 	} else if year%400 == 0 {
// 		return true
// 	}
// 	return false

// }
// func main() {
// 	fmt.Println(isLeapYear(2000))
// 	fmt.Println(isLeapYear(1900))
// 	fmt.Println(isLeapYear(2024))
// 	fmt.Println(isLeapYear(2023))
// 	fmt.Println(isLeapYear(1600))
// }

//                                 5)
// func safeSquareRoot(n float64) (float64, error) {
// 	if n < 0 {
// 		return n, errors.New("can't take sqrt of negative")
// 	}
// 	return math.Sqrt(n), errors.New("can")

// }
//
//	func main() {
//		fmt.Println(safeSquareRoot(9))
//		fmt.Println(safeSquareRoot(2))
//		fmt.Println(safeSquareRoot(0))
//		fmt.Println(safeSquareRoot(-4))
//	}

//                            7)
// func Classic(number int) {
// 	a := 7
// 	b := 0

// 	for i := 1; i <= 10; i++ {
// 		b = a * i
// 		fmt.Println(b)
// 	}
// }

// func main() {
// 	Classic(7)
// }

// func Whilestyle(number int) {
// 	b := number
// 	for b < 1000 {
// 		b *= 2
// 	}
// 	fmt.Println(b)
// }

// func main() {
// 	Whilestyle(2)
// }

// func Rangeoverstring() {
// 	name := "Abdulaziz"
// 	for i, b := range name {
// 		fmt.Printf("%d%c\n", i, b)
// 	}

// }
// func main() {
// 	Rangeoverstring()
// }

// func Nestedfor() {
// 	for i := 0; i < 5; i++ {
// 		for j := 0; j < 5; j++ {
// 			fmt.Print("*")
// 		}
// 		fmt.Println()
// 	}
// }
// func main() {
// 	Nestedfor()
// }

//7)
// func Integration() {
// 	var (
// 		a int8  = -100
// 		b byte  = 65
// 		c rune  = 'A'
// 		d bool  = true
// 		e int64 = 1234567890123
// 	)
// 	fmt.Println(a)
// 	fmt.Println(b)
// 	fmt.Println(c)
// 	fmt.Println(d)
// 	fmt.Println(e)
// }
// func main() {
// 	Integration()
// }

//                             8)

// func multiTable() {

// 	for i := 1; i <= 5; i++ {
// 		fmt.Print(i, " ")
// 		for j := 1; j <= 5; j++ {
// 			fmt.Print(i*j, " ")
// 		}
// 		fmt.Println()
// 	}
// }

// func main() {
// 	multiTable()
// }

func section2() {
	for i := 1; i <= 30; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("FizzBuzz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else if i%3 == 0 {
			fmt.Println("Fizz")
		} else {
			fmt.Println(i)
		}
	}
}
func main() {
	section2()
}
