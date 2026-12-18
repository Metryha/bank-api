package main

import (
	"account/package/accounts"
	createaccount "account/package/createAccount"
	"account/package/deposit"
	getbalance "account/package/getBalance"
	"account/package/transfer"
	"account/package/withdraw"
	"fmt"
	"net/http"
)

var AccountBD = make(map[int]int)

func main() {
	http.HandleFunc("/create", createAccountCall)
	http.HandleFunc("/balance", getBalancdeCall)
	http.HandleFunc("/deposit", depositCall)
	http.HandleFunc("/withdraw", withdrawCall)
	http.HandleFunc("/transfer", transferCall)
	http.HandleFunc("/accounts", accountsCall)
	http.ListenAndServe(":8080", nil)
}

func createAccountCall(w http.ResponseWriter, r *http.Request) {
	result := createaccount.CreateAccount(w, r, AccountBD)
	fmt.Fprint(w, result)
}

func getBalancdeCall(w http.ResponseWriter, r *http.Request) {
	id, balance, err := getbalance.GetBalance(w, r, AccountBD)

	if err != nil {
		fmt.Fprint(w, "Произошла ошибка: ", err)
		return
	} else {
		fmt.Fprintf(w, "Счёт №%d\nБаланс: %d ₽", id, balance)
	}
}

func depositCall(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "./web/deposit.html")
		return
	}

	result, err := deposit.Deposit(w, r, AccountBD)

	if err != nil {
		fmt.Fprint(w, "Ошибка: ", err)
		return
	}

	fmt.Fprint(w, result)
}

func withdrawCall(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "./web/withdraw.html")
		return
	}

	result, err := withdraw.Withdraw(w, r, AccountBD)

	if err != nil {
		fmt.Fprint(w, "ошибка: ", err)
		return
	}
	fmt.Fprint(w, result)
}

func transferCall(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "./web/transfer.html")
		return
	}

	result, err := transfer.Transfer(w, r, AccountBD)

	if err != nil {
		fmt.Fprint(w, "ошибка: ", err)
		return
	}

	fmt.Fprint(w, result)
}

func accountsCall(w http.ResponseWriter, r *http.Request) {
	accounts.Accounts(w, r, AccountBD)
}
