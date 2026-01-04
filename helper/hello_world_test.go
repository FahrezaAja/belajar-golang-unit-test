package helper

import "testing"

func TestHelloWorld(t *testing.T){
	result := HelloWorld("Eja")
	if result != "Hello Eja"{
		panic("result is not eja")
	}
}