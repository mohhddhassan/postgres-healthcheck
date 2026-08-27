package main

import (
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"context"
	"time"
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

func(db Database) Connect() (*pgx.Conn,error)  {
		ctx,cancel := context.WithTimeout(context.Background(),5*time.Second,)
		defer cancel()

		dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",db.User,db.Password,db.Host,db.Port,db.Database)
		conn, err := pgx.Connect(ctx,dsn)

		if err != nil {
			return nil,fmt.Errorf("Postgres connection Failed : %w",err)
		}
		return conn,nil
	}	

func main(){
	database := Database{
		Host :"localhost",
		Port :5433,
		User :"postgres",
		Password : "postgres",
		Database: "tester",
	}
	result := 0
	err := database.validate()
	if err != nil {
		fmt.Println(err)
		return
	}

	conn, err := database.Connect() 
	if err != nil{
		fmt.Println(err)
		return
	}

	ctx := context.Background()
	res := conn.QueryRow(ctx,"SELECT 1;")
	err = res.Scan(&result)

	defer conn.Close(ctx)
	
	if err != nil{
		fmt.Println(err)
		return
	}
	if result == 1{
		fmt.Println("Postgres HealthCheck Successful")
	}
}
