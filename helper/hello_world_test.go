package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M){
	fmt.Println("Sebelum Unit Test")
	m.Run() //eksekusi semua unit test
	fmt.Println("Setelah Unit Test")
}

func TestHelloWorld(t *testing.T){
	result := HelloWorld("Eja")
	if result != "Hello Eja"{
		//jika menggunakan Fail maka kodingan function tetap dilanjutkan, namun jika menggunakan FailNow maka kodingan function akan berhenti dan lanjut ke function selanjutnya
		//jika menggunakan Error maka menampilkan error dan langsung menggunakan Fail, jika menggunakan Fatal maka menampilkan error dan langsung menggunakan FailNow
		t.Fatal("harusnya Hello eja tapi ternyata " + result)
	}
	fmt.Println("TestHelloWorld passed")
}

//jika menggunakan assert maka akan memanggil fail
//jika menggunakan require maka akan memanggil failnow
func TestHelloWorldAssertion(t *testing.T){ //ini menggunakan library testify
	result := HelloWorld("Eja")
	require.Equal(t, "Hello Eja", result, "harusnya Hello eja tapi ternyata " + result)
	fmt.Println("TestHelloWorldAssortion passed")

}

func TestSkip(t *testing.T){
	if runtime.GOOS == "windows"{
		t.Skip("Tidak bisa dijalankan di windows")
	}

	result := HelloWorld("Eja")
	require.Equal(t, "Hello Eja", result, "Result must be 'Hello eja'")
	
}