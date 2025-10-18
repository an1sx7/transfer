package controllers

import (
  "os"
  "github.com/gofiber/fiber/v2"
  "github.com/an1sx7/transfer/initializers"
  "github.com/an1sx7/transfer/models"
  "github.com/joho/godotenv"
  "github.com/google/uuid"
  "golang.org/x/crypto/bcrypt"
)

func Upload(c *fiber.Ctx) error {
  err:=godotenv.Load()
  
  if err != nil {
    return err
  }
  
  dsn:=os.Getenv("DSN")
  
  db,err:=initializers.Connect(dsn)
  
  if err != nil {
    return err
  }
  
  file,err:=c.FormFile("file")
  password:=c.FormValue("password")
  
  if err != nil {
    return err
  }
  
  filePath:="./uploads/" + file.Filename
  
  if err:=c.SaveFile(file,filePath);err != nil {
    return err
  }
  
  id:=uuid.New()
  
  if err != nil {
    return err
  }
  
  bytes,err:=bcrypt.GenerateFromPassword([]byte(password),10)
  
  if err != nil {
    return err
  }
  
  hashed:=string(bytes)
  
  newFile:=models.File{
    RoomId:id.String(),
    FilePath:filePath,
    Password:hashed,
  }
  
  db.Create(&newFile)
  
  return c.Render("room",fiber.Map{
    "RoomUrl":c.Protocol() + "://" + c.Hostname() + "/room/" + id.String(),
  })
  
}

func Room(c *fiber.Ctx) error {
  path:=c.Locals("filePath")
  
  if path == nil {
    return c.SendString("no path")
  }
  
  return c.Download(path.(string))
}