package middleware

import (
  "os"
  "github.com/gofiber/fiber/v2"
  "github.com/an1sx7/transfer/initializers"
  "github.com/an1sx7/transfer/models"
  "github.com/joho/godotenv"
  "golang.org/x/crypto/bcrypt"
)

func Check(c *fiber.Ctx) error {
  roomId:=c.Params("roomId")
  
  err:=godotenv.Load()
  
  if err != nil {
    return err
  }
  
  dsn:=os.Getenv("DSN")
  
  db,err:=initializers.Connect(dsn)
  
  if err != nil {
    return err
  }
  
  switch c.Method() {
    case "GET":
      return c.Render("password",fiber.Map{
        "RoomId":roomId,
      })
    case "POST":
      password:=c.FormValue("password")
    
      var file models.File
  
      db.Where("room_id = ?",roomId).First(&file)
      
      err:=bcrypt.CompareHashAndPassword([]byte(file.Password),[]byte(password))
      
      if err != nil {
        return c.SendString("invalid password")
      }
      
      c.Locals("filePath",file.FilePath)
      
      return c.Next()
      
  }
  
  return c.Next()
  
}