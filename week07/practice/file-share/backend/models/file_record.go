package models

import "time"

// FileRecord 上传文件元数据，对应表 file_info
type FileRecord struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	FileName     string    `gorm:"column:file_name;size:255;not null" json:"fileName"`
	StoredName   string    `gorm:"column:stored_file_name;size:255;not null" json:"storedFileName"`
	FilePath     string    `gorm:"column:file_path;size:512;not null" json:"filePath"`
	FileSize     int64     `gorm:"column:file_size;not null" json:"fileSize"`
	FileType     string    `gorm:"column:file_type;size:128;not null" json:"fileType"`
	UploadTime   time.Time `gorm:"column:upload_time;not null" json:"uploadTime"`
}

func (FileRecord) TableName() string {
	return "file_info"
}
