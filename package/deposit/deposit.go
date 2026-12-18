package deposit

import (
	"errors"
	"net/http"
	"strconv"
)

func Deposit(w http.ResponseWriter, r *http.Request, account map[int]int) (string, error) {
	accountID := r.FormValue("id")
	amount := r.FormValue("amount")
	id, err := strconv.Atoi(accountID)
	amountNumber, errAmount := strconv.Atoi(amount)

	if errAmount != nil {
		return "", errors.New("некорректная сумма")
	}
	if err != nil {
		return "", errors.New("укажите коректный счет")
	}
	_, ok := account[id]

	if ok == false {
		return "", errors.New("Счет не найден")
	}

	if amountNumber <= 0 {
		return "", errors.New("Сумма не может быть отрицательной или равно 0")
	} else {
		account[id] += amountNumber
	}
	return "Succes", nil
}
