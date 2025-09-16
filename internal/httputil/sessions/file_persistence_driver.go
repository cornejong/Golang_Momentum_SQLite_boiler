package sessions

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vmihailenco/msgpack/v5"
)

var (
	ErrNotFound       error = errors.New("session not found")
	ErrSessionExpired error = errors.New("session has expired")
)

type FilePersistenceDriver[T Session] struct {
	directory  string
	fileSuffix string
}

func NewFilePersistenceDriver[T Session](directory string, suffix string) *FilePersistenceDriver[T] {
	return &FilePersistenceDriver[T]{
		directory:  strings.TrimRight(directory, "/"),
		fileSuffix: strings.Trim(suffix, " /."),
	}
}

func (d *FilePersistenceDriver[T]) Get(sessionID string) (T, error) {
	var empty T

	filename := d.getPathByIdentifier(sessionID)
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return empty, ErrNotFound
	}

	session, err := d.decodeSessionFile(filename)
	if err != nil {
		return empty, err
	}

	if session.GetExpiresAt().Before(time.Now()) {
		return empty, ErrSessionExpired
	}

	return session, nil
}

func (d *FilePersistenceDriver[T]) GetAll() (map[string]T, error) {
	sessions := map[string]T{}

	files, err := os.ReadDir(d.directory)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() || file.Name() == "." || file.Name() == ".." || !strings.HasSuffix(file.Name(), d.fileSuffix) {
			slog.Info(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Skipping file (%s): Not a valid session file\n", file.Name()))
			continue
		}

		path := filepath.Join(d.directory, file.Name())
		session, err := d.decodeSessionFile(path)
		if err != nil {
			// TODO: restructure log to be a real slog
			slog.Error(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Error while opening or decoding the session file (%s): %s\nRemoving Session file...\n", file.Name(), err))

			if err := os.Remove(path); err != nil {
				// TODO: restructure log to be a real slog
				slog.Error(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Error while removing expired session (%s) file: %s\n", session.GetID(), err))
			}

			continue
		}

		if session.GetExpiresAt().Before(time.Now()) {
			// TODO: restructure log to be a real slog
			slog.Info(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Skipping session with ID %s: Session has expired\n", session.GetID()))
			if err := os.Remove(path); err != nil {
				// TODO: restructure log to be a real slog
				slog.Error(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Error while removing expired session (%s) file: %s\n", session.GetID(), err))
				continue
			}

			// TODO: restructure log to be a real slog
			slog.Info(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Removed expired session file for session with ID %s\n", session.GetID()))
			continue
		}

		sessions[session.GetID()] = session

		// TODO: restructure log to be a real slog
		slog.Info(fmt.Sprintf("[Sessions] [FilePersistenceDriver] Loaded persisted session with ID '%s'\n", session.GetID()))
	}

	return sessions, nil
}

func (d *FilePersistenceDriver[T]) Persist(session T) error {
	filename := d.getPathByIdentifier(session.GetID())

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	bytes, err := msgpack.Marshal(session)
	if err != nil {
		return err
	}

	_, err = file.Write(bytes)
	if err != nil {
		return err
	}

	return nil
}

func (d *FilePersistenceDriver[T]) Destroy(ses T) error {
	path := d.getPathByIdentifier(ses.GetID())
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return ErrNotFound
	}

	return os.Remove(path)
}

func (d *FilePersistenceDriver[T]) getPathByIdentifier(identifier string) string {
	return fmt.Sprintf("%s/%s.%s", d.directory, identifier, d.fileSuffix)
}

func (d *FilePersistenceDriver[T]) decodeSessionFile(filePath string) (T, error) {
	var empty T

	file, err := os.Open(filePath)
	if err != nil {
		return empty, err
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return empty, err
	}

	var session T
	if err = msgpack.Unmarshal(bytes, &session); err != nil {
		return empty, err
	}

	return session, nil
}
