package repository

import (
	"encoding/json"
	"expense-tracker/models"
	"os"
)

type jsonRepo struct {
	filePath string
}

func NewJSONRepo(path string) models.ExpenseRepository {
	return &jsonRepo{filePath: path}
}

func (r *jsonRepo) GetAll() ([]models.Expense, error) {
	file, err := os.ReadFile(r.filePath)
	if err != nil {
		return []models.Expense{}, nil
	}
	var expenses []models.Expense
	err = json.Unmarshal(file, &expenses)
	return expenses, err
}

func (r *jsonRepo) SaveAll(expenses []models.Expense) error {
	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}