package main

import (
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"context"
)

type Database struct {
	Host	 string
	Port	 int
	User 	 string
	Password string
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
		User :"postgres",
		Password : "postgres"
		Database: "tester",
	}

	err := database.validate()
	if err != nil{
		fmt.Println(err)
	}
	func(db Database) Connect() (*pgx.conn,err){
		ctx,cancel := context.WithTime(context.Background(),5*time.Second)
		defer cancel()

		dsn := fmt.Sprintf("postgres://%s:%s@%s:%d%s",db.User,db.Pasword,db.Host,db.Port,db.database)
		conn, err := pgx.Connect(ctx,dsn)
		if err !=null{
			return nil,fmt.Errorf("Postgres connection Failed : %w",err)
		}
		return conn,nill
	}	
	conn, err := database.Connect() 
	
}