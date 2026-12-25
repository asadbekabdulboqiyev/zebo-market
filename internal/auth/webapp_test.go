package auth

import (
	"net/url"
	"strconv"
	"testing"
	"time"
)

func TestValidateInitData_Valid(t *testing.T) {
	botToken := "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"
	now := time.Now().Unix()
	initData := SignInitData(map[string]string{
		"query_id":    "AAHdF6IQAAAAAN0XohDhrOrc",
		"user":        `{"id":279058397,"first_name":"Asadbek","last_name":"T","username":"asadbek","language_code":"uz"}`,
		"auth_date":   strconv.FormatInt(now, 10),
		"start_param": "shop_1",
	}, botToken)

	got, err := ValidateInitData(initData, botToken, 24*time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.User.ID != 279058397 {
		t.Fatalf("user id: %d", got.User.ID)
	}
	if got.User.Username != "asadbek" {
		t.Fatalf("username: %s", got.User.Username)
	}
	if got.StartParam != "shop_1" {
		t.Fatalf("start_param: %s", got.StartParam)
	}
}

func TestValidateInitData_InvalidHash(t *testing.T) {
	botToken := "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"
	now := time.Now().Unix()
	initData := SignInitData(map[string]string{
		"user":      `{"id":1,"first_name":"X"}`,
		"auth_date": strconv.FormatInt(now, 10),
	}, botToken)

	// tamper
	vals, _ := url.ParseQuery(initData)
	vals.Set("user", `{"id":999,"first_name":"Hacker"}`)
	tampered := vals.Encode()

	_, err := ValidateInitData(tampered, botToken, 24*time.Hour)
	if err != ErrInvalidHash {
		t.Fatalf("expected ErrInvalidHash, got %v", err)
	}
}

func TestValidateInitData_Expired(t *testing.T) {
	botToken := "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"
	old := time.Now().Add(-48 * time.Hour).Unix()
	initData := SignInitData(map[string]string{
		"user":      `{"id":1,"first_name":"X"}`,
		"auth_date": strconv.FormatInt(old, 10),
	}, botToken)

	_, err := ValidateInitData(initData, botToken, 24*time.Hour)
	if err != ErrExpired {
		t.Fatalf("expected ErrExpired, got %v", err)
	}
}

func TestValidateInitData_MissingHash(t *testing.T) {
	_, err := ValidateInitData("user=%7B%22id%22%3A1%7D&auth_date=1", "token", time.Hour)
	if err != ErrMissingHash {
		t.Fatalf("expected ErrMissingHash, got %v", err)
	}
}

func TestValidateInitData_WrongToken(t *testing.T) {
	botToken := "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11"
	now := time.Now().Unix()
	initData := SignInitData(map[string]string{
		"user":      `{"id":1,"first_name":"X"}`,
		"auth_date": strconv.FormatInt(now, 10),
	}, botToken)

	_, err := ValidateInitData(initData, "wrong-token", 24*time.Hour)
	if err != ErrInvalidHash {
		t.Fatalf("expected ErrInvalidHash, got %v", err)
	}
}
