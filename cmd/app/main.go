package main

import (
	// "fmt"
    ch2 "gopher/chpy2"
)

// func incr (p *int) (int, string) {
//     *p++
//     return *p, "sucess"
// }

func main() {
    ch2.Echo()
    // v := 1
    // incr(&v)
    // fmt.Println(incr(&v))
    // var f, err  = os.Open("C:/Users/visha/Downloads/Sharpme/Gopher/cmd/app/main.go")
    // fmt.Println(f, "   ", err)
    // f.Close()
}

// // Function to increment each element of the array
// func incrementArray(arr *[5]int) {
//     for i:= range arr {
//         arr[i]++ // Increment each element by 1
//     }
// }

// func main() {
//     // values := [5]int{8,5,6,9,3}
    
//     // // Modifying the array
//     // incrementArray(&values)
    
//     // fmt.Println("Incremented array:", values)
// }

// package main


// import (
// 	// "gopher/chpy2"
// 	// "os"
// 	// "strconv"
// 	"fmt"
// )
// func main() {
// 	nums := []int{8,5,2,3,6,4}

// 	for i,j := range nums {
// 		fmt.Println(i," ",j)
// 	}
// }

// func main() {
// 	const untypeInt = 64.123456780912384567809;
// 	const x = 999999999999999999999999999999
// 	var typeInt uint16 = 65535;
// 	fmt.Printf("Value: %g and type:%T\n",untypeInt,untypeInt)
// 	fmt.Printf("Value: %d and type:%T\n",typeInt,typeInt)
// 	// fmt.Printf("Value: %T and type:%T",x,x)
// 	fmt.Printf(x)
// }

// func main() {
// 	fmt.Printf("%v Program is Running\n", os.Args[0])
// 	if len(os.Args) == 1 {
// 		fmt.Println("Please Provide Args name: age:")
// 		return
// 	}

// 	name := os.Args[1]
// 	age, err := strconv.Atoi(os.Args[2])
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	user := chpy2.GetUser(name,age)
// 	chpy2.PrintUser(user)

// }


// import (
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"encoding/json"
// )

// func main () {
// 	http.HandleFunc("/", handler)
// 	http.HandleFunc("/hello", handler2)
// 	log.Fatal(http.ListenAndServe("localhost:8000",nil))
// }

// func handler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintf(w, "URL.PATH = %q\n", r.URL.Path)
// }

// func handler2(w http.ResponseWriter, r *http.Request) {
// 	// Set response header to JSON
// 	w.Header().Set("Content-Type", "application/json")

// 	// Create response data
// 	resp := map[string]string{
// 		"message": "Here is response",
// 	}

// 	// Encode and send JSON
// 	json.NewEncoder(w).Encode(resp)
// }















// package main

// import (
// 	"os"
// 	"net/http"
// 	"time"
// 	"io"
// 	"io/ioutil"
// 	"fmt"
// )

// func main () {
// 	start := time.Now()
// 	ch := make(chan string)
// 	for _, url := range os.Args[1:] {
// 		go fetch(url, ch)
// 	}
// 	for range os.Args[1:] {
// 		fmt.Println(<-ch)
// 	}
// 	fmt.Printf("%.2f elapsed\n", time.Since(start).Seconds())
// }

// func fetch(url string, ch chan<- string) {
// 	start := time.Now()
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		ch <- fmt.Sprint(err)
// 		return
// 	}
// 	nbytes, err := io.Copy(ioutil.Discard, resp.Body)
// 	resp.Body.Close()
// 	if err != nil {
// 		ch <- fmt.Sprintf("while reading %s %v", url, err)
// 	}
// 	secs := time.Since(start).Seconds()
// 	ch <- fmt.Sprintf("%.2f %7d %s", secs, nbytes, url)
// }


// package main

// import (
// 	// "fmt"
// 	// "os"
// 	// "bufio"
// 	// "strings"
// 	// "slice"
// 	// "math/rand"
// 	chpy "gopher/chpy"
// 	// user "gopher/users"
// )

// func main() {
// 	chpy.GetReq()
// 	// counts := make(map[string]int)
// 	// input := bufio.NewScanner(os.Stdin)
// 	// for input.Scan() {
// 	// 	counts[input.Text()]++
// 	// }
// 	// for line,n := range counts {
// 	// 	fmt.Printf("%d\t%s\n",n,line)
// 	// }

// }


// func main() {
//     // Print all command-line arguments
//     fmt.Println("All args:", os.Args)

//     // Print just the program name
//     fmt.Println("Program name:", os.Args[0])
// 	var s slice = "Here are Args->"
//     fmt.Println(s,strings.Join(os.Args[1:],", "))

//     // Check if an argument is provided
//     if len(os.Args) > 1 {
//         fmt.Println("First argument:", os.Args[1])
//     } else {
//         fmt.Println("No arguments provided.")
//     }
// }

// type users Struct (
// 	var name string;
// 	var phone string;
// )

// func main() {

// 	var s, sep string
// 	for i := 1; i < len(os.Args); i++ {
// 		s += sep + os.Args[i]
// 		sep = " "
// 	}
// 	fmt.Println(s)
// 	fmt.Println("dshfdhj")
// }
// func main () {
// 	fmt.Println(chpy.OnySum(2,6))
// 	fmt.Println(user.UserHandler())

// 	var u users;
// 	u.name = "Gopher"
// 	phone = "jdah"



// fmt.Println("Hello")
// 	fmt.Println(rand.Intn(10))
// 	var a int = rand.Intn(100)
// 	b := rand.Intn(45)
// 	fmt.Println(sum(a,b))
// 	fmt.Println(split(sum(a,b))) 
// }

// func split(sum int) (x ,y int) {
// 	x = sum/3
// 	y = sum-x
// 	return
// }

// func sum(a int,b int) int {
// 	return a+b
// }