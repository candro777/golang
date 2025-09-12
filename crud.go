package main

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

type Company struct {
	ID   int
	Name string
}

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite", "./companies.db")
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	query := `
	CREATE TABLE IF NOT EXISTS companies (
		companies_id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	)`

	_, err = db.Exec(query)
	return err
}

func closeDB() {
	if db != nil {
		db.Close()
		fmt.Println("SQLite connection closed")
	}
}

func checkMixedCharacters(input string) bool {
	latinPattern := regexp.MustCompile(`[a-zA-Z]`)
	cyrillicPattern := regexp.MustCompile(`[а-яА-ЯёЁ]`)

	hasLatin := latinPattern.MatchString(input)
	hasCyrillic := cyrillicPattern.MatchString(input)

	return hasLatin && hasCyrillic
}

func CompaniesCreate(name string) {
	name = strings.TrimSpace(name)

	if name == "" || checkMixedCharacters(name) {
		fmt.Println("Некорректное имя")
		return
	}

	query := `INSERT INTO companies (name) VALUES (?) RETURNING companies_id`

	var companyID int
	err := db.QueryRow(query, name).Scan(&companyID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			fmt.Println("Ошибка: вы ввели значение которое уже есть в базе")
		} else {
			fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		}
		return
	}

	fmt.Printf("Добавлена новая строка, id: %d, name '%s'\n", companyID, name)
}

func CompaniesRetrieveAll() {
	query := `SELECT companies_id, name FROM companies ORDER BY companies_id ASC`

	rows, err := db.Query(query)
	if err != nil {
		fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		return
	}
	defer rows.Close()

	var companies []Company
	for rows.Next() {
		var c Company
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			fmt.Printf("[INFO] Ошибка при сканировании: %v\n", err)
			return
		}
		companies = append(companies, c)
	}

	if err = rows.Err(); err != nil {
		fmt.Printf("[INFO] Ошибка: %v\n", err)
		return
	}

	if len(companies) == 0 {
		fmt.Println("Ничего нет")
		return
	}

	fmt.Println("Список компаний:")
	for _, company := range companies {
		fmt.Printf("ID: %d, Название: %s\n", company.ID, company.Name)
	}
}

func CompaniesRetrieve(id int) {
	query := `SELECT companies_id, name FROM companies WHERE companies_id = ?`

	var company Company
	err := db.QueryRow(query, id).Scan(&company.ID, &company.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("Ошибка: нет значения в базе")
		} else {
			fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		}
		return
	}

	fmt.Printf("ID: %d, Название: %s\n", company.ID, company.Name)
}

func CompaniesUpdate(id int) {
	queryCheck := `SELECT companies_id, name FROM companies WHERE companies_id = ?`

	var existingCompany Company
	err := db.QueryRow(queryCheck, id).Scan(&existingCompany.ID, &existingCompany.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("Объект не найден с id %d\n", id)
		} else {
			fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		}
		return
	}

	fmt.Print("Введите новое имя company: ")
	var newName string
	fmt.Scanln(&newName)
	newName = strings.TrimSpace(newName)

	if newName == "" || checkMixedCharacters(newName) {
		fmt.Println("Некорректное имя")
		return
	}

	queryUpdate := `UPDATE companies SET name = ? WHERE companies_id = ?`
	result, err := db.Exec(queryUpdate, newName, id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			fmt.Println("Ошибка: вы ввели значение которое уже есть в базе")
		} else {
			fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		}
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		fmt.Printf("Название компании '%s' изменено на: '%s'\n", existingCompany.Name, newName)
	}
}

func CompaniesDelete(id int) {
	queryCheck := `SELECT companies_id, name FROM companies WHERE companies_id = ?`

	var company Company
	err := db.QueryRow(queryCheck, id).Scan(&company.ID, &company.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("Нет строки с id: %d\n", id)
		} else {
			fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		}
		return
	}

	queryDelete := `DELETE FROM companies WHERE companies_id = ?`
	result, err := db.Exec(queryDelete, id)
	if err != nil {
		fmt.Printf("[INFO] Ошибка при работе с SQLite: %v\n", err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		fmt.Printf("Строка удалена c id %d (название: %s)\n", id, company.Name)
	}
}

func CompaniesDeleteMany(ids []string) {
	var deletedCompanies []Company
	deletedCount := 0

	for _, idStr := range ids {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}

		// Проверяем существование и получаем информацию
		queryCheck := `SELECT companies_id, name FROM companies WHERE companies_id = ?`
		var company Company
		err = db.QueryRow(queryCheck, id).Scan(&company.ID, &company.Name)
		if err != nil {
			continue
		}

		// Удаляем
		queryDelete := `DELETE FROM companies WHERE companies_id = ?`
		_, err = db.Exec(queryDelete, id)
		if err != nil {
			continue
		}

		deletedCompanies = append(deletedCompanies, company)
		deletedCount++
	}

	fmt.Printf("Удалено строк: %d\n", deletedCount)
	if deletedCount == 0 {
		fmt.Println("Ничего не удалось удалить")
	} else {
		fmt.Println("Удаленные компании:")
		for _, company := range deletedCompanies {
			fmt.Printf("  ID: %d, Название: %s\n", company.ID, company.Name)
		}
	}
}

func CompaniesSearch(searchValues map[string]string, limit, offset int) []Company {
	if len(searchValues) == 0 {
		return nil
	}

	var conditions []string
	var values []interface{}

	for key, value := range searchValues {
		conditions = append(conditions, fmt.Sprintf("LOWER(%s) LIKE LOWER(?)", key))
		values = append(values, "%"+value+"%")
	}

	query := fmt.Sprintf(`
		SELECT companies_id, name 
		FROM companies 
		WHERE %s 
		LIMIT ? OFFSET ?`,
		strings.Join(conditions, " AND "))

	values = append(values, limit, offset)

	rows, err := db.Query(query, values...)
	if err != nil {
		fmt.Printf("[INFO] Ошибка при поиске: %v\n", err)
		return nil
	}
	defer rows.Close()

	var results []Company
	for rows.Next() {
		var company Company
		err := rows.Scan(&company.ID, &company.Name)
		if err != nil {
			fmt.Printf("[INFO] Ошибка при сканировании: %v\n", err)
			return nil
		}
		results = append(results, company)
	}

	return results
}
