package db

import (
	"errors"
	"fmt"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(t *Task) (int64, error) {
	schema := "INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)"
	res, err := DB.Exec(schema, t.Date, t.Title, t.Comment, t.Repeat)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func TasksByTime(tm string, limit int) ([]*Task, error) {
	tasks := make([]*Task, 0, limit)
	rows, err := DB.Query("SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?", tm, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		task := &Task{}
		if err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		task.ID = fmt.Sprint(id)
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}
func TasksByText(txt string, limit int) ([]*Task, error) {
	tasks := make([]*Task, 0, limit)
	txt = "%" + txt + "%"
	rows, err := DB.Query("SELECT id, date, title, comment, repeat FROM scheduler WHERE comment LIKE ? OR title LIKE ? ORDER BY date LIMIT ?", txt, txt, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		task := &Task{}
		if err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		task.ID = fmt.Sprint(id)
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func Tasks(limit int) ([]*Task, error) {
	tasks := make([]*Task, 0, limit)
	rows, err := DB.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		task := &Task{}
		if err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		task.ID = fmt.Sprint(id)
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	var id_new int64
	task := &Task{}
	err := DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id).Scan(&id_new, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, err
	}
	task.ID = fmt.Sprint(id_new)
	return task, nil
}

func UpdateTask(task *Task) error {
	query := "UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?"
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("incorrect id for updating task")
	}
	return nil
}

func DeleteTask(id string) error {
	var id_new int64
	var err error
	id_new, err = strconv.ParseInt(id, 10, 64)
	if err != nil {
		return err
	}

	query := "DELETE FROM scheduler WHERE id = ?"
	res, err := DB.Exec(query, id_new)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return errors.New("Задача не найдена")
	}

	return nil

}

func UpdateDate(id string, date string) error {
	var id_new int64
	var err error
	id_new, err = strconv.ParseInt(id, 10, 64)
	if err != nil {
		return err
	}

	query := "UPDATE scheduler SET date = ? WHERE id = ?"
	res, err := DB.Exec(query, date, id_new)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return errors.New("Задача не найдена")
	}

	return nil

}
