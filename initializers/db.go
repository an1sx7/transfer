package initializers

import (
  "gorm.io/gorm"
  "gorm.io/driver/postgres"
)

func Connect(dsn string)(*gorm.DB,error){
  db,err:=gorm.Open(postgres.Open(dsn),&gorm.Config{})
  return db,err
}