package usecase_test

import (
	"context"
	"errors"
	"testing"

	"app/domain/account"
	"app/usecase"
)

type fakeHasher struct {
	err error
}

func (f fakeHasher) Hash(_ context.Context, password account.Password) (string, error) {
	if f.err != nil {
		return "", f.err
	}

	return "hashed:" + password.Plain(), nil
}

type fakeUsers struct {
	saved []account.User
	err   error
}

func (f *fakeUsers) Save(_ context.Context, user account.User) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, user)

	return nil
}

func TestCreateUser(t *testing.T) {
	errHash := errors.New("hash failed")
	valid := usecase.CreateUserInput{Name: "Daichi", Email: "Learner@Example.com", Password: "password"}

	testCases := []struct {
		name    string
		input   usecase.CreateUserInput
		hashErr error
		saveErr error
		wantErr error
	}{
		{name: "作成できる", input: valid},
		{
			name:    "名前が不正",
			input:   usecase.CreateUserInput{Email: valid.Email, Password: valid.Password},
			wantErr: account.ErrNameRequired,
		},
		{
			name:    "メールアドレスが不正",
			input:   usecase.CreateUserInput{Name: valid.Name, Email: "learner", Password: valid.Password},
			wantErr: account.ErrInvalidEmail,
		},
		{
			name:    "パスワードが不正",
			input:   usecase.CreateUserInput{Name: valid.Name, Email: valid.Email, Password: "short"},
			wantErr: account.ErrPasswordTooShort,
		},
		{name: "ハッシュ化に失敗", input: valid, hashErr: errHash, wantErr: errHash},
		{name: "メールアドレスが登録済み", input: valid, saveErr: account.ErrEmailTaken, wantErr: account.ErrEmailTaken},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			users := &fakeUsers{err: tc.saveErr}
			createUser := usecase.NewCreateUser(fakeHasher{err: tc.hashErr}, users)

			err := createUser.Execute(t.Context(), tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if len(users.saved) != 0 {
					t.Errorf("saved users = %d, want 0", len(users.saved))
				}
				return
			}

			if len(users.saved) != 1 {
				t.Fatalf("saved users = %d, want 1", len(users.saved))
			}
			got := users.saved[0]
			if got.Name.String() != "Daichi" || got.Email.String() != "learner@example.com" || got.PasswordHash != "hashed:password" {
				t.Errorf("saved user = %+v", got)
			}
		})
	}
}
