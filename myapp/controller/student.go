package controller

import (
	"encoding/json"
	"myapp/model"
	"net/http"
)

func AddStudent(w http.ResponseWriter, r *http.Request) {
	var stud model.Student

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&stud)
	if err != nil {
		w.Write([]byte(err.Error()))
		return
	}

	r.Body.Close()

	dbErr := stud.Create()
	if dbErr != nil {
		w.Write([]byte(dbErr.Error()))
		return
	}

	w.Write([]byte("response success"))
}
