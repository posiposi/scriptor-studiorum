package account

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxNameLength     = 255
	maxEmailLength    = 255
	minPasswordLength = 8
	// bcrypt が扱える上限
	maxPasswordBytes = 72
)

var (
	ErrNameRequired     = errors.New("名前を入力してください")
	ErrNameTooLong      = errors.New("名前は255文字以内で入力してください")
	ErrInvalidEmail     = errors.New("メールアドレスの形式で入力してください")
	ErrEmailTaken       = errors.New("このメールアドレスは登録済みです")
	ErrPasswordTooShort = errors.New("パスワードは8文字以上で入力してください")
	ErrPasswordTooLong  = errors.New("パスワードは72バイト以内で入力してください")
)

type User struct {
	Name         Name
	Email        Email
	PasswordHash string
}

type Name struct {
	value string
}

func NewName(s string) (Name, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Name{}, ErrNameRequired
	}
	if utf8.RuneCountInString(s) > maxNameLength {
		return Name{}, ErrNameTooLong
	}

	return Name{value: s}, nil
}

func (n Name) String() string {
	return n.value
}

type Email struct {
	value string
}

func NewEmail(s string) (Email, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	address, err := mail.ParseAddress(s)
	if err != nil || address.Address != s || !isASCII(s) || utf8.RuneCountInString(s) > maxEmailLength {
		return Email{}, ErrInvalidEmail
	}

	return Email{value: s}, nil
}

func (e Email) String() string {
	return e.value
}

// DB の照合順序がアクセント記号を区別せず別表記が同じ利用者に一致するため ASCII に限る
func isASCII(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r > unicode.MaxASCII })
}

type Password struct {
	value string
}

func NewPassword(s string) (Password, error) {
	if utf8.RuneCountInString(s) < minPasswordLength {
		return Password{}, ErrPasswordTooShort
	}
	if len(s) > maxPasswordBytes {
		return Password{}, ErrPasswordTooLong
	}

	return Password{value: s}, nil
}

func (p Password) Plain() string {
	return p.value
}
