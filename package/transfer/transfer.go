package transfer

import (
	"errors"
	"net/http"
	"strconv"
)

func Transfer(w http.ResponseWriter, r *http.Request, account map[int]int) (string, error) {
	accountID := r.FormValue("id")
	accountID2 := r.FormValue("id1")
	amount := r.FormValue("amount")
	id, err := strconv.Atoi(accountID)
	amountNumber, errAmount := strconv.Atoi(amount)
	id2, errAccount2 := strconv.Atoi(accountID2)

	if err != nil || errAccount2 != nil {
		return "", errors.New("Укажите коректный счет")
	}
	if id == id2 {
		return "", errors.New("Нельзя перевести на один и тот же счет")
	}
	value, ok := account[id]
	_, okAccount2 := account[id2]

	if ok == false || okAccount2 == false {
		return "", errors.New("счет не найден")
	}
	if errAmount != nil {
		return "", errors.New("введите коректную сумму перевода")
	}
	if amountNumber <= 0 {
		return "", errors.New("Сумма перевода не может быть отрицательной или равна 0")
	}
	if value < amountNumber {
		return "", errors.New("Сумма больше того, что есть на счете")
	}
	account[id] -= amountNumber
	account[id2] += amountNumber
	return "Success", nil
}
