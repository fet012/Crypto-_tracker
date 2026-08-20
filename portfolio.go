package main
import (
	"net/http"
	"encoding/json"
	"fmt"
)

type User struct{
	id int
	password string
	portfolio []Portfolio
}
var users = []User{}

type Portfolio struct{
	coin string
	amount float64
}

func createUser(password string) User{
	user := User {
		id: len(users) + 1,
		password: password,
		portfolio: 	[]Portfolio{},
	}
	users = append(users, user)
	return user
}

func newPortfolio(coin string, amount float64 ) Portfolio{
	return Portfolio{
		coin: coin,
		amount: amount,
	}

}

func Login(password string) bool{
	for _, user := range users {
		if password == user.password{
			fmt.Println("Login successfull")
			return true
		}
	}
	fmt.Println("Invalid password")
	return false
}

func GetPrice(coinID string) float64{
	url := "https://api.coingecko.com/api/v3/simple/price?ids=" + coinID + "&vs_currencies=usd"

	resp, err := http.Get(url)
	if err != nil{
		fmt.Println("Error: ", err)
		return 0
	}
	defer resp.Body.Close()
	var result map[string]map[string]float64
	json.NewDecoder(resp.Body).Decode(result)
	return result[coinID]["usd"]
}

func addCoin(userID int, coin string, amount float64){
	for i, user := range users{
		if user.id == userID{
			users[i].portfolio = append(users[i].portfolio, Portfolio{
				coin: coin,
				amount: amount,
			})
			fmt.Println("Coin Added")
			return
		}
	}
}