package getbalance

import (
	"errors"
	"net/http"
	"strconv"
)

func GetBalance(w http.ResponseWriter, r *http.Request, account map[int]int) (int, int, error) {
	accountID := r.URL.Query().Get("id")
	id, err := strconv.Atoi(accountID)
	if err != nil {
		return 0, 0, errors.New("укажите коректный счет")
	}
	value, ok := account[id]

	if ok == false {
		return 0, 0, errors.New("счет не найден")
	} else {
		return id, value, nil
	}
}
