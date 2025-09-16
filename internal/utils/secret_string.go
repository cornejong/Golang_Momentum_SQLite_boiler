package util

import "log/slog"

type SecretString string

// Reveal returns the actual underlying string value
func (s SecretString) Reveal() string {
	return string(s)
}

func (s SecretString) String() string {
	return "[SecretString]"
}

func (s SecretString) GoString() string {
	return "[SecretString]"
}

func (s SecretString) MarshalText() ([]byte, error) {
	return []byte("[SecretString]"), nil
}

func (s SecretString) LogValue() slog.Value {
	return slog.StringValue("[SecretString]")
}
