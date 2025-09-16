package file

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileType string

const (
	FileTypeAudio    FileType = "audio"
	FileTypeImage    FileType = "image"
	FileTypeVideo    FileType = "video"
	FileTypeDocument FileType = "document"
)

type File struct {
	ID string

	Type      FileType
	Path      string
	Name      string
	Extension string // e.g., "mp3", "wav", "jpg"
	MimeType  string // e.g., "audio/mpeg", "image/jpeg"
	Size      int64

	Duration   time.Duration // Duration for audio files
	Bitrate    int
	SampleRate int
	Channels   int

	Checksum string // MD5 or SHA256 checksum of the file
	Hash     string

	ModTime time.Time // Last modified time

	CreatedAt time.Time
	CreatedBy string
	DeletedAt *time.Time
	DeletedBy string
}

// ###################################################
// #                 Constructors
// ###################################################

func NewFile() *File {
	return &File{}
}

func NewEmptyFile() *File {
	return &File{}
}

func NewFileFromPath(path string) *File {
	file := &File{
		Path:      path,
		CreatedAt: time.Now(),
	}

	if info, err := os.Stat(path); err == nil {
		file.Size = info.Size()

		file.Name = filepath.Base(path)
		ext := filepath.Ext(path)
		if ext != "" {
			file.Extension = strings.TrimPrefix(ext, ".")
		}

		file.MimeType = mime.TypeByExtension(ext)

		if file.MimeType != "" {
			switch {
			case strings.HasPrefix(file.MimeType, "audio/"):
				file.Type = FileTypeAudio
			case strings.HasPrefix(file.MimeType, "image/"):
				file.Type = FileTypeImage
			case strings.HasPrefix(file.MimeType, "video/"):
				file.Type = FileTypeVideo
			default:
				file.Type = FileTypeDocument
			}
		}

		if f, err := os.Open(path); err == nil {
			defer f.Close()

			md5Hash := md5.New()
			sha256Hash := sha256.New()

			if _, err := io.Copy(io.MultiWriter(md5Hash, sha256Hash), f); err == nil {
				file.Checksum = fmt.Sprintf("%x", md5Hash.Sum(nil))
				file.Hash = fmt.Sprintf("%x", sha256Hash.Sum(nil))
			}
		}
	}

	return file
}

// ###################################################
// #                   File Funcs
// ###################################################

func (f *File) Open() (*os.File, error) {
	return os.Open(f.Path)
}
