package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func mainMenu() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nМеню:")
		fmt.Println("1. Создать company")
		fmt.Println("2. Получить всех company")
		fmt.Println("3. Получить company по ID")
		fmt.Println("4. Обновить данные company")
		fmt.Println("5. Удалить company")
		fmt.Println("6. Удалить несколько company")
		fmt.Println("7. Поиск по name")
		fmt.Println("8. Выход")

		fmt.Print("Выберите действие: ")
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Введите имя company: ")
			scanner.Scan()
			name := strings.TrimSpace(scanner.Text())
			CompaniesCreate(name)

		case "2":
			CompaniesRetrieveAll()

		case "3":
			fmt.Print("Введите ID компании: ")
			scanner.Scan()
			idStr := strings.TrimSpace(scanner.Text())

			if id, err := strconv.Atoi(idStr); err == nil {
				CompaniesRetrieve(id)
			} else {
				fmt.Println("Не число!!!")
			}

		case "4":
			fmt.Print("Введите ID company: ")
			scanner.Scan()
			idStr := strings.TrimSpace(scanner.Text())

			if id, err := strconv.Atoi(idStr); err == nil {
				CompaniesUpdate(id)
			} else {
				fmt.Println("Не число!!!")
			}

		case "5":
			fmt.Print("Введите ID компании: ")
			scanner.Scan()
			idStr := strings.TrimSpace(scanner.Text())

			if id, err := strconv.Atoi(idStr); err == nil {
				CompaniesDelete(id)
			} else {
				fmt.Println("Не число!!!")
			}

		case "6":
			fmt.Print("Введите список ID компаний через запятую: ")
			scanner.Scan()
			idsInput := strings.TrimSpace(scanner.Text())

			parts := strings.Split(idsInput, ",")
			var numbers []string

			for _, part := range parts {
				cleanPart := strings.TrimSpace(part)
				if _, err := strconv.Atoi(cleanPart); err == nil {
					numbers = append(numbers, cleanPart)
				}
			}

			CompaniesDeleteMany(numbers)

		case "7":
			fmt.Print("Введите имя для поиска: ")
			scanner.Scan()
			nameInput := strings.TrimSpace(scanner.Text())

			fmt.Print("Введите количество результатов (по умолчанию 5): ")
			scanner.Scan()
			limitStr := strings.TrimSpace(scanner.Text())

			limit := 5
			if limitInput, err := strconv.Atoi(limitStr); err == nil && limitInput > 0 {
				limit = limitInput
			}

			fmt.Print("Введите смещение (по умолчанию 0): ")
			scanner.Scan()
			offsetStr := strings.TrimSpace(scanner.Text())

			offset := 0
			if offsetInput, err := strconv.Atoi(offsetStr); err == nil && offsetInput >= 0 {
				offset = offsetInput
			}

			searchValues := map[string]string{
				"name": nameInput,
			}

			results := CompaniesSearch(searchValues, limit, offset)

			fmt.Println("Результаты поиска:")
			if len(results) == 0 {
				fmt.Println("Ничего не удалось найти")
			} else {
				fmt.Println("Найдены компании:")
				for _, company := range results {
					fmt.Printf("ID: %d, Название: %s\n", company.ID, company.Name)
				}
			}

		case "8":
			fmt.Println("Выход из программы...")
			return

		default:
			fmt.Println("Некорректный выбор.")
		}
	}
}

func main() {
	err := initDB()
	if err != nil {
		log.Fatal("Ошибка инициализации БД:", err)
	}
	defer closeDB()

	fmt.Println("Successfully connected to SQLite database")

	mainMenu()
}
