package main

import (
	"net/http"
	"strconv"
	"strings"
)

type Employee struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Department string  `json:"department"`
	Position   string  `json:"position"`
	Salary     float64 `json:"salary"`
	IsActive   *bool   `json:"isActive"`
}

const columns = "id, name, department, position, salary, is_active"

func scanItem(row scanner) (Employee, error) {
	var item Employee
	err := row.Scan(&item.ID, &item.Name, &item.Department, &item.Position, &item.Salary, &item.IsActive)
	return item, err
}

func (a app) list(w http.ResponseWriter, r *http.Request) {
	query := "SELECT " + columns + " FROM employees"
	var args []any
	if value := strings.TrimSpace(r.URL.Query().Get("department")); value != "" {
		query += " WHERE lower(department)=lower($1)"
		args = append(args, value)
	}
	rows, err := a.db.QueryContext(r.Context(), query+" ORDER BY id", args...)
	if err != nil {
		fail(w, err)
		return
	}
	items, err := collect(rows, scanItem)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, items)
}

func (a app) get(w http.ResponseWriter, r *http.Request) {
	key, err := id(r)
	if err != nil {
		fail(w, err)
		return
	}
	item, err := scanItem(a.db.QueryRowContext(r.Context(), "SELECT "+columns+" FROM employees WHERE id=$1", key))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, item)
}

func (a app) create(w http.ResponseWriter, r *http.Request) {
	var item Employee
	if err := decode(w, r, &item); err != nil {
		fail(w, err)
		return
	}
	if !(validText(&item.Name, 100) && validText(&item.Department, 100) && validText(&item.Position, 100) && item.Salary >= 0 && item.Salary <= 9999999999.99) {
		fail(w, problem{400, "Проверьте обязательные поля и числовые ограничения"})
		return
	}
	if item.IsActive == nil {
		active := true
		item.IsActive = &active
	}
	created, err := scanItem(a.db.QueryRowContext(r.Context(), "INSERT INTO employees (name,department,position,salary,is_active) VALUES ($1,$2,$3,$4,$5) RETURNING "+columns, item.Name, item.Department, item.Position, item.Salary, item.IsActive))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Location", "/employees/"+strconv.Itoa(created.ID))
	reply(w, 201, created)
}

func (a app) update(w http.ResponseWriter, r *http.Request) {
	key, err := id(r)
	if err != nil {
		fail(w, err)
		return
	}
	var item Employee
	if err := decode(w, r, &item); err != nil {
		fail(w, err)
		return
	}
	if !(validText(&item.Name, 100) && validText(&item.Department, 100) && validText(&item.Position, 100) && item.Salary >= 0 && item.Salary <= 9999999999.99) || item.IsActive == nil {
		fail(w, problem{400, "Проверьте поля сотрудника, включая isActive"})
		return
	}
	saved, err := scanItem(a.db.QueryRowContext(r.Context(), "UPDATE employees SET name=$1, department=$2, position=$3, salary=$4,is_active=$5 WHERE id=$6 RETURNING "+columns, item.Name, item.Department, item.Position, item.Salary, item.IsActive, key))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, saved)
}

func (a app) delete(w http.ResponseWriter, r *http.Request) {
	key, err := id(r)
	if err == nil {
		err = a.remove(r.Context(), "DELETE FROM employees WHERE id=$1", key)
	}
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 204, nil)
}

func (a app) statistics(w http.ResponseWriter, r *http.Request) {
	var total, active int
	var average float64
	err := a.db.QueryRowContext(r.Context(), "SELECT COUNT(*), COUNT(*) FILTER (WHERE is_active), COALESCE(ROUND(AVG(salary),2),0) FROM employees").Scan(&total, &active, &average)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"totalEmployees": total, "activeEmployees": active, "averageSalary": average})
}
