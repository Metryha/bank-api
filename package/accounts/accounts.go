package accounts

import (
	"fmt"
	"net/http"
)

func Accounts(w http.ResponseWriter, r *http.Request, account map[int]int) {
	for key, value := range account {
		fmt.Fprint(w, "Номер счета: ", key)
		fmt.Fprint(w, "баланс счета:", account[value])
	}
}
