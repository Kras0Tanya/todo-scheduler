package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Task structure
type Task struct {
	ID      string `json:"id,omitempty"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask adds a task to the scheduler table
func AddTask(task *Task) (int64, error) {
	if db == nil {
		return 0, errors.New("database not initialized")
	}
	if task.Title == "" {
		return 0, errors.New("title is required")
	}
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// Tasks retrieves a list of tasks with a limit
func Tasks(limit int, search string) ([]*Task, error) {
	if db == nil {
		return nil, errors.New("database not initialized")
	}

	var query strings.Builder
	query.WriteString(`SELECT id, date, title, comment, repeat FROM scheduler`)

	var args []interface{}
	if search != "" {
		// check if search is a date in format 02.01.2006
		parsedTime, err := time.Parse("02.01.2006", search)
		if err == nil {
			// convert to 20060102 format
			date := parsedTime.Format("20060102")
			query.WriteString(` WHERE date = ?`)
			args = append(args, date)
		} else {
			// treat as substring search
			query.WriteString(` WHERE title LIKE ? OR comment LIKE ?`)
			likeSearch := "%" + search + "%"
			args = append(args, likeSearch, likeSearch)
		}
	}
	query.WriteString(` ORDER BY date LIMIT ?`)
	args = append(args, limit)

	rows, err := db.Query(query.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// ensure tasks is never nil, return empty slice if no tasks
	if tasks == nil {
		return []*Task{}, nil
	}
	return tasks, nil
}

// GetTask returns a task by ID
func GetTask(conn *sql.DB, id string) (*Task, error) {
	var t Task
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	err := conn.QueryRow(query, id).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}
	return &t, nil
}

// UpdateTask updates a task by ID
func UpdateTask(conn *sql.DB, task *Task) error {
	query := `UPDATE scheduler 
			  SET date=?, title=?, comment=?, repeat=? 
			  WHERE id=?`
	res, err := conn.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("incorrect id for updating task")
	}
	return nil
}

// UpdateDate updates only the task date by ID
func UpdateDate(conn *sql.DB, next string, id string) error {
	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := conn.Exec(query, next, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("incorrect id for updating date")
	}
	return nil
}

// DeleteTask deletes a task by ID
func DeleteTask(conn *sql.DB, id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := conn.Exec(query, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}
	return nil
}
