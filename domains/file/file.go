package file

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cornejong/gowaveform/waveform"
	"github.com/go-audio/wav"
	"github.com/hajimehoshi/go-mp3"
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

	Checksum        string // MD5 or SHA256 checksum of the file
	Hash            string
	FingerprintRaw  []byte
	FingerprintHash string
	Waveform        string // SVG waveform representation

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

	// Get file info
	if info, err := os.Stat(path); err == nil {
		file.Size = info.Size()

		// Extract file name and extension
		file.Name = filepath.Base(path)
		ext := filepath.Ext(path)
		if ext != "" {
			file.Extension = strings.TrimPrefix(ext, ".")
		}

		// Determine MIME type
		file.MimeType = mime.TypeByExtension(ext)

		// Determine file type based on MIME type
		if file.MimeType != "" {
			switch {
			case strings.HasPrefix(file.MimeType, "audio/"):
				file.Type = FileTypeAudio
				extractAudioMetadata(file, path)
			case strings.HasPrefix(file.MimeType, "image/"):
				file.Type = FileTypeImage
			case strings.HasPrefix(file.MimeType, "video/"):
				file.Type = FileTypeVideo
			default:
				file.Type = FileTypeDocument
			}
		}

		// Calculate checksums for non-audio files
		if f, err := os.Open(path); err == nil {
			defer f.Close()

			// Calculate MD5 and SHA256
			md5Hash := md5.New()
			sha256Hash := sha256.New()

			// Use a multiwriter to calculate both hashes in one pass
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

// extractAudioMetadata extracts duration, bitrate, sample rate, and other audio metadata
func extractAudioMetadata(f *File, path string) {
	// First get basic metadata
	if file, err := os.Open(path); err == nil {
		defer file.Close()

		file.Seek(0, 0)

		ext := strings.ToLower(f.Extension)
		switch ext {
		case "mp3":
			extractMP3Metadata(f, file)
		case "wav":
			extractWAVMetadata(f, file)
		default:
			extractGenericAudioMetadata(f, file)
		}

		// Generate waveform for audio files
		if f.Duration > 0 {
			result, err := waveform.NewFromAudioFile(path, waveform.DefaultConfig())
			if err != nil {
				slog.Error("Failed to create new waveform instance from file", "error", err, "path", path)
				f.Waveform = "" // Fallback if waveform generation fails
			} else {
				bytes, err := result.GenerateSVG()
				if err == nil {
					f.Waveform = string(bytes)
				} else {
					slog.Error("Failed to generate waveform", "error", err, "path", path)
					f.Waveform = "" // Fallback if SVG generation fails
				}
			}
		}

		file.Seek(0, 0)

		// TODO: Calculate fingerprint (chromaprint)

		md5Hash := md5.New()
		sha256Hash := sha256.New()

		if _, err := io.Copy(io.MultiWriter(md5Hash, sha256Hash), file); err == nil {
			f.Checksum = fmt.Sprintf("%x", md5Hash.Sum(nil))
			f.Hash = fmt.Sprintf("%x", sha256Hash.Sum(nil))
		}
	}
}

// extractMP3Metadata extracts metadata from MP3 files
func extractMP3Metadata(f *File, file *os.File) {
	if decoder, err := mp3.NewDecoder(file); err == nil {
		// Calculate duration by reading through the entire file
		var totalSamples int64
		buf := make([]byte, 4096)

		for {
			n, err := decoder.Read(buf)
			if err != nil {
				if err == io.EOF {
					break
				}
				return
			}
			// Each frame contains samples, calculate based on bytes read
			totalSamples += int64(n) / 4 // 16-bit stereo = 4 bytes per sample
		}

		// MP3 typically has 44100 Hz sample rate
		f.SampleRate = decoder.SampleRate()
		f.Duration = time.Duration(totalSamples*int64(time.Second)) / time.Duration(f.SampleRate)

		// Estimate bitrate based on file size and duration
		if f.Duration > 0 {
			f.Bitrate = int((f.Size * 8) / int64(f.Duration.Seconds()))
		}

		// MP3 is typically stereo
		f.Channels = 2
	}
}

// extractWAVMetadata extracts metadata from WAV files
func extractWAVMetadata(f *File, file *os.File) {
	if decoder := wav.NewDecoder(file); decoder != nil {
		if decoder.IsValidFile() {
			format := decoder.Format()
			if format != nil {
				f.SampleRate = int(format.SampleRate)
				f.Channels = int(format.NumChannels)

				// Calculate duration
				totalFrames := decoder.PCMLen()
				if f.SampleRate > 0 {
					f.Duration = time.Duration(totalFrames) * time.Second / time.Duration(f.SampleRate)
				}

				// Calculate bitrate (bits per second)
				// Assuming 16-bit samples (common for WAV)
				bitsPerSample := 16
				f.Bitrate = f.SampleRate * f.Channels * bitsPerSample
			}
		}
	}
}

// extractGenericAudioMetadata provides basic metadata extraction for other audio formats
func extractGenericAudioMetadata(f *File, file *os.File) {
	// For formats we don't have specific decoders for,
	// we can only estimate based on file size and common audio parameters

	// Common audio parameters as fallback
	f.SampleRate = 44100 // Common sample rate
	f.Channels = 2       // Assume stereo
	f.Bitrate = 128000   // Assume 128 kbps

	// Very rough duration estimate based on bitrate assumption
	if f.Bitrate > 0 {
		durationSeconds := (f.Size * 8) / int64(f.Bitrate)
		f.Duration = time.Duration(durationSeconds) * time.Second
	}
}
