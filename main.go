package main
import (
	"fmt"
	"net/http"
)
var shortGolang = "Watch Go crash course"
var fullGolang = "Watch Nana's Golang Full Course"
var rewardDessert = "Reward myself with a donut"
var taskItems = []string{shortGolang, fullGolang, rewardDessert}


func main(){
	http.HandleFunc("/", helloUser)
	http.HandleFunc("/show-tasks", showTasks)
	http.ListenAndServe(":8080", nil)
}

func showTasks(writer http.ResponseWriter, *http.Request){
	for _, task := range taskItems {
		fmt.Fprintln(writer, task)
	}
}

func helloUser(writer http.ResponseWriter, *http.Request){
	var greeting = "Hello user. Welcome to our TodoList App!"
	fmt.Fprintln(writer, greeting)
}
