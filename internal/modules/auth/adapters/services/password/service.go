package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	defaultArgon2Time    uint32 = 3
	defaultArgon2Memory  uint32 = 64 * 1024
	defaultArgon2Threads uint8  = 4
	defaultArgon2KeyLen  uint32 = 32
	argon2SaltLen               = 16
)

type argon2IDParams struct {
	Version int
	Time    uint32
	Memory  uint32
	Threads uint8
	KeyLen  uint32
}

type Service struct {
	params argon2IDParams
}

func New() *Service {
	return &Service{
		params: argon2IDParams{
			Version: argon2.Version,
			Time:    defaultArgon2Time,
			Memory:  defaultArgon2Memory,
			Threads: defaultArgon2Threads,
			KeyLen:  defaultArgon2KeyLen,
		},
	}
}

func (s *Service) Hash(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, s.params.Time, s.params.Memory, s.params.Threads, s.params.KeyLen)

	return encodeArgon2IDPHC(s.params, salt, hash)
}

func (s *Service) Verify(password, encoded string) bool {
	params, salt, expectedHash, err := decodeArgon2IDPHC(encoded)
	if err != nil {
		return false
	}
	if params.Version != argon2.Version {
		return false
	}

	actualHash := argon2.IDKey([]byte(password), salt, params.Time, params.Memory, params.Threads, params.KeyLen)

	return subtle.ConstantTimeCompare(expectedHash, actualHash) == 1
}

func encodeArgon2IDPHC(params argon2IDParams, salt, hash []byte) (string, error) {
	if len(salt) == 0 {
		return "", errors.New("argon2 salt is empty")
	}

	if len(hash) == 0 {
		return "", errors.New("argon2 hash is empty")
	}

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		params.Version, params.Memory, params.Time, params.Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func decodeArgon2IDPHC(encoded string) (argon2IDParams, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return argon2IDParams{}, nil, nil, errors.New("invalid argon2 phc format")
	}

	if parts[1] != "argon2id" {
		return argon2IDParams{}, nil, nil, errors.New("unsupported argon2 variant")
	}

	versionPart, ok := strings.CutPrefix(parts[2], "v=")
	if !ok {
		return argon2IDParams{}, nil, nil, errors.New("invalid argon2 version")
	}

	version, err := strconv.Atoi(versionPart)
	if err != nil {
		return argon2IDParams{}, nil, nil, errors.Join(errors.New("parse argon2 version"), err)
	}

	params, err := parseArgon2Params(parts[3])
	if err != nil {
		return argon2IDParams{}, nil, nil, err
	}

	params.Version = version
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return argon2IDParams{}, nil, nil, errors.Join(errors.New("decode argon2 salt"), err)
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return argon2IDParams{}, nil, nil, errors.Join(errors.New("decode argon2 hash"), err)
	}

	if len(hash) == 0 {
		return argon2IDParams{}, nil, nil, errors.New("argon2 hash is empty")
	}

	params.KeyLen = uint32(len(hash))

	return params, salt, hash, nil
}

func parseArgon2Params(raw string) (argon2IDParams, error) {
	var params argon2IDParams

	var memory, timeCost, threads uint64
	if _, err := fmt.Sscanf(raw, "m=%d,t=%d,p=%d", &memory, &timeCost, &threads); err != nil {
		return argon2IDParams{}, errors.Join(errors.New("parse argon2 params"), err)
	}

	params.Memory = uint32(memory)
	params.Time = uint32(timeCost)
	params.Threads = uint8(threads)

	return params, nil
}
