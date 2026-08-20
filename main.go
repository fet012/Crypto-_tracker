package main
import "fmt"

func main() {
	// Create a user
	user := createUser("password124")
	fmt.Println("User created! ID:", user.id)

	// Login
	Login("wrongpassword")
	Login("password124")

	// Add coins
	addCoin(user.id, "bitcoin", 0.5)
	addCoin(user.id, "ethereum", 2.0)

	// Get live price
	btcPrice := GetPrice("bitcoin")
	fmt.Println("Bitcoin price: $", btcPrice)

	// Print portfolio
	fmt.Println("\nYour Portfolio:")
	for _, coin := range users[0].portfolio {
		price := GetPrice(coin.coin)
		value := price * coin.amount
		fmt.Printf("%v | Amount: %v | Price: $%v | Value: $%v\n", coin.coin, coin.amount, price, value)
	}
}