package model

import "myapp/datastore/postgres"

type Course struct {
	CID        string `json:"cid"` // matches DB column cid
	CourseName string `json:"coursename"`
}

const queryInsertCourse = "INSERT INTO course (cid, coursename) VALUES ($1, $2);"
const queryGetCourse = "SELECT cid, coursename FROM course WHERE cid = $1;"
const queryUpdateCourse = "UPDATE course SET coursename=$2 WHERE cid=$1;"
const queryDeleteCourse = "DELETE FROM course WHERE cid=$1;"
const queryGetAllCourses = "SELECT cid, coursename FROM course;"

func (c *Course) Create() error {
	_, err := postgres.Db.Exec(queryInsertCourse, c.CID, c.CourseName)
	return err
}

func (c *Course) Read() error {
	return postgres.Db.QueryRow(queryGetCourse, c.CID).
		Scan(&c.CID, &c.CourseName)
}

func (c *Course) Update(id string) error {
	_, err := postgres.Db.Exec(queryUpdateCourse, id, c.CourseName)
	c.CID = id

	return err
}

func (c *Course) Delete(id string) error {
	_, err := postgres.Db.Exec(queryDeleteCourse, id)
	return err
}

func (c *Course) GetAll() ([]Course, error) {
	rows, err := postgres.Db.Query(queryGetAllCourses)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.CID, &c.CourseName); err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}

	return courses, nil
}
