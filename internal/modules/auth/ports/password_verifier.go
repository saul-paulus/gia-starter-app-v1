package ports

type PasswordVerifier interface {
	Compare(hashedPassword, password string) error
}
