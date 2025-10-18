package models

type File struct {
  ID uint `gorm:"primarykey"json:"id"`
  RoomId string `json:"room_id"`
  FilePath string `json:"file_path"`
  Password string `json:"password"`
}