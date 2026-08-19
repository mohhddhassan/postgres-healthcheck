package main

import (
	"errors"
	"fmt"
)

type Database struct {
	Host	 string
	Port	 int
	User 	 string
	Database string
}

func (db Database) validate() error {
	var errs []error
	if db.Host == ""{
		errs =  append(errs, errors.New("Host should not be Empty"))
	}
	if db.Port < 0 || db.Port > 65535 {
		errs = append(errs, fmt.Errorf("Port Invalid: %d, range should be between 1 and 65535", db.Port))
	}
	if db.User ==""{
		errs = append(errs, errors.New("User should not be Empty"))
	}
	if db.Database==""{
		errs = append(errs, errors.New("Database should not be Empty"))
	}
	if len(errs)>0{
		return errors.Join(errs...)
	}
	return nil
}
func main(){
	database := Database{
		Host :"localhost",
		Port :90000,
		User :"",
		Database: "Testing",
	}

	err := database.validate()
	if err != nil{
		fmt.Println(err)
	}
}