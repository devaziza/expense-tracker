package main

import (
	"expense-tracker/repository"
	"expense-tracker/usecase"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	repo := repository.NewJSONRepo("expenses.json")
	uc := usecase.NewExpenseUsecase(repo)

	if len(os.Args) < 2 {
		fmt.Println("Ulanyş: add, list, delete, summary")
		return
	}

	switch os.Args[1] {
	case "add":
		fs := flag.NewFlagSet("add", flag.ExitOnError)
		desc := fs.String("description", "", "desc")
		amt := fs.Float64("amount", 0, "amount")
		fs.Parse(os.Args[2:])

		id, err := uc.Add(*desc, *amt)
		if err != nil {
			fmt.Println("Säwlik:", err)
		} else {
			fmt.Printf("Goşuldy (ID: %d)\n", id)
		}

	case "list":
		exps, _ := uc.List()
		fmt.Println("ID  Sene        Düşündiriş      Mukdar")
		for _, e := range exps {
			fmt.Printf("%-3d %-10s  %-15s $%.2f\n", e.ID, e.Date, e.Description, e.Amount)
		}

	case "summary":
		fs := flag.NewFlagSet("summary", flag.ExitOnError)
		month := fs.Int("month", 0, "month")
		fs.Parse(os.Args[2:])

		total, _ := uc.GetSummary(*month)
		if *month > 0 {
			fmt.Printf("%s aýy üçin jemi: $%.2f\n", time.Month(*month), total)
		} else {
			fmt.Printf("Umumy jem: $%.2f\n", total)
		}

	case "delete":
		fs := flag.NewFlagSet("delete", flag.ExitOnError)
		id := fs.Int("id", 0, "id")
		fs.Parse(os.Args[2:])

		if err := uc.Delete(*id); err != nil {
			fmt.Println("Säwlik:", err)
		} else {
			fmt.Println("Öçürildi!")
		}
	}
}