package family

import (
	"encoding/json"
	"testing"
)

func TestMemberJSON(t *testing.T) {
	data, err := json.Marshal(Member{UserID: "id", Name: "Ayu", Email: "ayu@example.test", Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"user_id":"id","name":"Ayu","email":"ayu@example.test","role":"owner"}`
	if string(data) != want {
		t.Fatalf("Member JSON = %s, want %s", data, want)
	}
}
