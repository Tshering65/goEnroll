package controller

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// test case 1 for registered admin
func TestAdmLogin(t *testing.T) {
	// api endpoint to call
	url := "http://localhost:8080/login"

	// data of type byte slice
	var jsonStr = []byte(`{"email":"pc@gmail.com", "password":"pass"}`)

	// create http request
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))

	// set request header
	req.Header.Set("Content-Type", "application/json")

	// create client
	client := &http.Client{}

	// send request
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	// read response
	body, _ := io.ReadAll(resp.Body)

	// validate status code
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	expResp := `{"message":"login success"}`

	// validate response body
	assert.JSONEq(t, expResp, string(body))
}

// test case 2 for admin which does not exist
func TestAdmUserNotExist(t *testing.T) {
	url := "http://localhost:8080/login"

	var data = []byte(`{"email": "tsh@msitprogram.net", "password":"pass1"}`)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(data))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	assert.JSONEq(t, `{"error":"sql: no rows in result set"}`, string(body))
}
