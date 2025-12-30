package scripts

import (
	"encoding/json"
	"fmt"
	"os"
)

func readUsersFromFile(path string) ([]JsonUser, error) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println("err occured", err)
		return nil, err
	}
	defer f.Close()

	var users []JsonUser
	if err := json.NewDecoder(f).Decode(&users); err != nil {
		return nil, err
	}

	fmt.Println("len of users: ", len(users))
	return users, nil
}
