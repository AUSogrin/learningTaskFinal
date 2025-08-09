package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

type Task struct {
	ID      string `json:"id" db:"id"`
	Date    string `json:"date" db:"date"`
	Title   string `json:"title" db:"title"`
	Comment string `json:"comment" db:"comment"`
	Repeat  string `json:"repeat" db:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat)
	          VALUES (?, ?, ?, ?)`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}
func Tasks(limit int, search string) ([]*Task, error) {
	var tasks []*Task
	var rows *sql.Rows
	var err error

	if search != "" {
		if date, parseErr := time.Parse("02.01.2006", search); parseErr == nil {
			searchDate := date.Format("20060102")
			rows, err = DB.Query(
				`SELECT id, date, title, comment, repeat FROM scheduler 
				WHERE date = ? ORDER BY date LIMIT ?`,
				searchDate, limit)

		} else {
			searchPattern := "%" + search + "%"
			rows, err = DB.Query(
				`SELECT id, date, title, comment, repeat FROM scheduler 
			WHERE title LIKE ? OR comment LIKE ?
			ORDER BY date LIMIT ?`,
				searchPattern, searchPattern, limit)
		}
	} else {
		rows, err = DB.Query(
			`SELECT id, date, title, comment, repeat FROM scheduler
		ORDER BY date LIMIT ?`, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task Task
		var id int64
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = fmt.Sprint(id)
		tasks = append(tasks, &task)
	}

	if err = rows.Err(); err != nil {

		return nil, err
	}

	if tasks == nil {
		tasks = []*Task{}
	}
	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	var task Task
	var dbID int64

	err := DB.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		id,
	).Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, fmt.Errorf("task receipt error: %v", err)
	}
	task.ID = strconv.FormatInt(dbID, 10)
	return &task, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler
	SET date = ?, title = ?, comment = ?, repeat = ?
	WHERE id = ?`

	res, err := DB.Exec(query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		task.ID,
	)

	if err != nil {
		return fmt.Errorf("update error: %v", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update verification error: %v", err)
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func UpdateDate(id string, date string) error {

	if id == "" {
		return fmt.Errorf("empty id")
	}

	if _, err := strconv.Atoi(id); err != nil {
		return fmt.Errorf("invalid id")
	}

	if _, err := time.Parse("20060102", date); err != nil {
		return fmt.Errorf("invalid date format")
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := DB.Exec(query, date, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func DeleteTask(id string) error {

	if id == "" {
		return fmt.Errorf("empty id")
	}

	if _, err := strconv.Atoi(id); err != nil {
		return fmt.Errorf("invalid id")
	}

	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
