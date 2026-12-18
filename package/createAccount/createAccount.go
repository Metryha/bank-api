package createaccount

import "net/http"

func CreateAccount(w http.ResponseWriter, r *http.Request, account map[int]int) string {
	var indexAccount int
	for key := range account {
		if key > indexAccount {
			indexAccount = key
		}
	}
	account[indexAccount+1] = 0
	return "Succes"
}
