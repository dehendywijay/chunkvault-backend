package hasher

import (
    "crypto/sha256"
    "fmt"
    "golang.org/x/crypto/bcrypt"
    "io"
)

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

func CheckPassword(password, hash string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func SHA256File(r io.Reader) (string, error) {
    h := sha256.New()
    if _, err := io.Copy(h, r); err != nil {
        return "", err
    }
    return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func SHA256Bytes(data []byte) string {
    h := sha256.Sum256(data)
    return fmt.Sprintf("%x", h)
}