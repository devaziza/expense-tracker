package usecase

import (
	"errors"
	"expense-tracker/models"
	"time"
)

type ExpenseUsecase struct {
	repo models.ExpenseRepository
}

func NewExpenseUsecase(r models.ExpenseRepository) *ExpenseUsecase {
	return &ExpenseUsecase{repo: r}
}

func (u *ExpenseUsecase) Add(desc string, amount float64) (int, error) {
	if desc == "" || amount <= 0 {
		return 0, errors.New("düşündiriş we mukdar dogry bolmaly")
	}

	expenses, _ := u.repo.GetAll()
	id := 1
	if len(expenses) > 0 {
		id = expenses[len(expenses)-1].ID + 1
	}

	newExp := models.Expense{
		ID:          id,
		Date:        time.Now().Format("2006-01-02"),
		Description: desc,
		Amount:      amount,
	}

	expenses = append(expenses, newExp)
	return id, u.repo.SaveAll(expenses)
}

func (u *ExpenseUsecase) List() ([]models.Expense, error) {
	return u.repo.GetAll()
}

func (u *ExpenseUsecase) Delete(id int) error {
	expenses, _ := u.repo.GetAll()
	var updated []models.Expense
	found := false

	for _, e := range expenses {
		if e.ID != id {
			updated = append(updated, e)
		} else {
			found = true
		}
	}

	if !found {
		return errors.New("çykdajy tapylmady")
	}
	return u.repo.SaveAll(updated)
}

func (u *ExpenseUsecase) GetSummary(month int) (float64, error) {
	expenses, _ := u.repo.GetAll()
	var total float64
	now := time.Now()

	for _, e := range expenses {
		t, _ := time.Parse("2006-01-02", e.Date)
		if month > 0 {
			if int(t.Month()) == month && t.Year() == now.Year() {
				total += e.Amount
			}
		} else {
			total += e.Amount
		}
	}
	return total, nil
}