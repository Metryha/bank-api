package withdraw

import (
	"errors"
	"net/http"
	"strconv"
)

func Withdraw(w http.ResponseWriter, r *http.Request, account map[int]int) (string, error) {
	accountID := r.FormValue("id")
	amount := r.FormValue("amount")
	id, err := strconv.Atoi(accountID)
	amountNumber, errAmount := strconv.Atoi(amount)

	if err != nil {
		return "", errors.New("Ошибка, введите коректный счет")
	} else if errAmount != nil {
		return "", errors.New("Укажите коректную сумму пополнения")
	}
	if amountNumber <= 0 {
		return "", errors.New("Сумма не может быть отрицательной или нулевой")
	}
	if amountNumber > account[id] {
		return "", errors.New("Сумма не может быть больше баланса")
	}
	_, ok := account[id]

	if ok == false {
		return "", errors.New("К сожалению, счет не найден")
	}

	account[id] -= amountNumber

	return "success", nil
}
