package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"

	"golang.org/x/text/unicode/norm"
)

const maxCategoryNameLength = 50

var (
	ErrCategoryNameRequired = errors.New("カテゴリ名を入力してください")
	ErrCategoryNameTooLong  = errors.New("カテゴリ名は50文字以内で入力してください")
	ErrCategoryNameTaken    = errors.New("このカテゴリ名は登録済みです")
	ErrCategoryInUse        = errors.New("学習記録で使用中のカテゴリは削除できません")
)

type Category struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   CategoryName
}

type CategoryName struct {
	value string
}

// DB の照合順序では半角カナの濁点付きの文字が全角と区別され重複を防げないため NFKC 正規化する
func NewCategoryName(s string) (CategoryName, error) {
	s = strings.TrimSpace(norm.NFKC.String(s))
	if s == "" {
		return CategoryName{}, ErrCategoryNameRequired
	}
	if utf8.RuneCountInString(s) > maxCategoryNameLength {
		return CategoryName{}, ErrCategoryNameTooLong
	}

	return CategoryName{value: s}, nil
}

// DB には Save を経由せずに書き込まれた値もありうるため、1件の不正な値で一覧全体が読めなくならないよう検証せずに復元する
func RestoreCategoryName(s string) CategoryName {
	return CategoryName{value: s}
}

func (n CategoryName) String() string {
	return n.value
}
