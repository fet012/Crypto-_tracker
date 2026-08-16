import "fmt"


type User struct{
	id int
	password string
	portfolio Portfolio
}
var users = []string{}

type Portfolio struct{
	coin string
	amount float64
}

func createUser(password string, portfolio Portfolio) User{
	return User {
		id: len(users) + 1,
		password: password,
		amount: portfolio,
	}
}

func login(password string){
	if password
	fmt.Println("Input just your password to login to your account: ")
}