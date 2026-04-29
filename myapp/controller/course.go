package controller

import (
	"database/sql"
	"encoding/json"
	"myapp/model"
	"myapp/utils/httpResp"
	"net/http"

	"github.com/gorilla/mux"
)

func AddCourse(w http.ResponseWriter, r *http.Request) {
	var c model.Course

	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	defer r.Body.Close()

	if err := c.Create(); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	httpResp.RespondWithJSON(w, http.StatusCreated, map[string]string{
		"status": "course added",
	})
}

func GetCourse(w http.ResponseWriter, r *http.Request) {
	cid := mux.Vars(r)["cid"]

	c := model.Course{CID: cid}

	err := c.Read()
	if err != nil {
		if err == sql.ErrNoRows {
			httpResp.RespondWithError(w, http.StatusNotFound, "course not found")
		} else {
			httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	httpResp.RespondWithJSON(w, http.StatusOK, c)
}

func UpdateCourse(w http.ResponseWriter, r *http.Request) {
	cid := mux.Vars(r)["cid"]

	var c model.Course

	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		httpResp.RespondWithError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	defer r.Body.Close()

	if err := c.Update(cid); err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	c.CID = cid

	httpResp.RespondWithJSON(w, http.StatusOK, c)
}

func DeleteCourse(w http.ResponseWriter, r *http.Request) {
	cid := mux.Vars(r)["cid"]

	c := model.Course{}

	if err := c.Delete(cid); err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	httpResp.RespondWithJSON(w, http.StatusOK, map[string]string{
		"status": "course deleted",
	})
}

func GetAllCourses(w http.ResponseWriter, r *http.Request) {
	var c model.Course

	courses, err := c.GetAll()
	if err != nil {
		httpResp.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	httpResp.RespondWithJSON(w, http.StatusOK, courses)
}
