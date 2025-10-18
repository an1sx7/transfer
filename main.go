package main 

import (
  "os"
  "github.com/gofiber/fiber/v2"
  "github.com/an1sx7/transfer/initializers"
  "github.com/an1sx7/transfer/models"
  "github.com/an1sx7/transfer/controllers"
  "github.com/an1sx7/transfer/middleware"
  "github.com/joho/godotenv"
  "github.com/gofiber/template/html/v2"
)

func main(){
  
  err:=godotenv.Load()
  
  if err != nil {
    panic(err)
  }
  
  dsn:=os.Getenv("DSN")
  db,err:=initializers.Connect(dsn)
  
  if err != nil {
    panic(err)
  }
  
  db.AutoMigrate(&models.File{})
  
  engine:=html.New("./views",".html")
  
  app:=fiber.New(fiber.Config{
    Views:engine,
  })
  
  app.Get("/",func(c *fiber.Ctx) error {
    return c.Render("index",fiber.Map{})
  })

  app.Post("/upload",controllers.Upload)

  app.All("/room/:roomId",middleware.Check,controllers.Room)

  port:=os.Getenv("PORT")
  
  app.Listen(":" + port)
}
