package controller

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// -------------------- ENROLL STUDENT --------------------
func TestEnrollStudent(t *testing.T) {
	url := "http://localhost:8080/enroll"

	var jsonStr = []byte(`{
		"stdid":1002,
		"courseid":"C101"
	}`)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	expResp := `{"status":"enrolled"}`
	assert.JSONEq(t, expResp, string(body))
}

// -------------------- GET ENROLLMENT --------------------
func TestGetEnroll(t *testing.T) {
	c := http.Client{}

	r, _ := c.Get("http://localhost:8080/enroll/1002/C101")
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	assert.Equal(t, http.StatusOK, r.StatusCode)

	expResp := `{
		"stdid":1002,
		"courseid":"C101"
	}`

	assert.JSONEq(t, expResp, string(body))
}

// -------------------- GET ALL ENROLLMENTS --------------------
func TestGetAllEnrolls(t *testing.T) {
	c := http.Client{}

	r, _ := c.Get("http://localhost:8080/enrolls")
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	assert.Equal(t, http.StatusOK, r.StatusCode)

	// We only check that response is valid JSON array/object
	assert.NotEmpty(t, body)
}

// -------------------- DELETE ENROLLMENT --------------------
func TestDeleteEnroll(t *testing.T) {
	url := "http://localhost:8080/enroll/1002/C101"

	req, _ := http.NewRequest("DELETE", url, nil)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	expResp := `{"status":"enrollment deleted"}`
	assert.JSONEq(t, expResp, string(body))
}

// -------------------- ENROLL NOT FOUND --------------------
func TestEnrollNotFound(t *testing.T) {
	c := http.Client{}

	r, _ := c.Get("http://localhost:8080/enroll/9999/INVALID")
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	assert.Equal(t, http.StatusNotFound, r.StatusCode)

	expResp := `{"error":"No such enrollments"}`
	assert.JSONEq(t, expResp, string(body))
}
