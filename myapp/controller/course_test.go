package controller

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// -------------------- ADD COURSE --------------------
func TestAddCourse(t *testing.T) {
	url := "http://localhost:8080/course/add"

	var jsonStr = []byte(`{
		"cid":"C101",
		"coursename":"Blockchain"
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

	expResp := `{"status":"course added"}`
	assert.JSONEq(t, expResp, string(body))
}

// -------------------- GET COURSE --------------------
func TestGetCourse(t *testing.T) {
	c := http.Client{}

	r, _ := c.Get("http://localhost:8080/course/C101")
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	assert.Equal(t, http.StatusOK, r.StatusCode)

	expResp := `{
		"cid":"C101",
		"coursename":"Blockchain"
	}`

	assert.JSONEq(t, expResp, string(body))
}

// -------------------- UPDATE COURSE --------------------
func TestUpdateCourse(t *testing.T) {
	url := "http://localhost:8080/course/C101"

	var jsonStr = []byte(`{
		"coursename":"Advanced Blockchain"
	}`)

	req, _ := http.NewRequest("PUT", url, bytes.NewBuffer(jsonStr))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// response usually returns updated object
	expResp := `{
		"cid":"C101",
		"coursename":"Advanced Blockchain"
	}`

	assert.JSONEq(t, expResp, string(body))
}

// -------------------- DELETE COURSE --------------------
func TestDeleteCourse(t *testing.T) {
	url := "http://localhost:8080/course/C101"

	req, _ := http.NewRequest("DELETE", url, nil)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	expResp := `{"status":"course deleted"}`
	assert.JSONEq(t, expResp, string(body))
}

// -------------------- COURSE NOT FOUND --------------------
func TestCourseNotFound(t *testing.T) {
	c := http.Client{}

	r, _ := c.Get("http://localhost:8080/course/C999")
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	assert.Equal(t, http.StatusNotFound, r.StatusCode)

	expResp := `{"error":"course not found"}`
	assert.JSONEq(t, expResp, string(body))
}
