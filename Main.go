package main

import "fmt"

func main() {
	//fmt.Println("hello world")
	//
	//fmt.Printf("hello %s", "hello")
	//
	//var number int = 123_123
	//fmt.Println(number)
	//
	//var stringText string = "string text"
	//fmt.Println(stringText)
	//
	//var flag bool = false
	//fmt.Println(flag)
	//
	//var testByte byte = 222
	//fmt.Println(testByte)
	//
	//var byteTest byte = 'h'
	//fmt.Println(byteTest)
	//
	////var intTest int32 = 23
	////var int64Test int64 = intTest
	////
	////if int64Test == intTest {
	////
	////}
	//
	//var runeTest rune = '😊'
	//fmt.Println(runeTest)
	//
	//var s = "hello world 😊"
	//fmt.Println(reflect.TypeOf(s))
	//
	//var sRune = ([]rune)(s)

	//var a float64 = 12345.67
	//var b float64 = 0.01
	//c := a + b
	//
	//fmt.Println(c)           // 12345.68          ← فقط ۶ رقم، گرد شده
	//fmt.Printf("%.20f\n", c) // 12345.6800000000002910  ← واقعی!
	//fmt.Printf("%.30f\n", c)
	//
	//price := 99.12
	//price2 := 10.1
	//
	//taxAmount := decimal.NewFromFloat(price * price2)
	//fmt.Println(reflect.TypeOf(taxAmount))
	//
	//fmt.Printf("قیمت نهایی: %.2f\n", taxAmount) // قیمت نهایی: 12345.68
	////fmt.Printf("%.30f\n", taxAmount)
	//
	//a := float64(0.1)
	//b := float64(0.2)
	//
	//x := a + b        // محاسبه با float64 → می‌شود 0.30000000000000004
	//y := float64(0.3) // تبدیل constant به float64 → می‌شود 0.29999999999999999
	//
	//fmt.Println(x == y) // false
	////if a == b {
	////	fmt.Println(true)
	////} else {
	////	fmt.Println(false)
	////}
	//
	//a1 := float64(0.1) + float64(0.2)
	//b2 := float64(0.3)
	//fmt.Println(a1 == b2)

	//z1 := complex(1.2, 2.2)
	//fmt.Println(z1)
	//fmt.Println(reflect.TypeOf(z1))
	//
	//var f1 float64 = 12.2
	//comp2 := complex(f1, 12)
	//fmt.Println(comp2)
	//fmt.Println(reflect.TypeOf(comp2))
	//
	//println(z1 + comp2)
	//println(real(comp2))
	//println(imag(comp2))

	var testStringImmutable string = "hello"
	//testStringImmutable[0] = 's'
	var newString string = "H" + testStringImmutable[1:]
	fmt.Println(newString)

	var testRuneInInt32 int32 = "s"

}
