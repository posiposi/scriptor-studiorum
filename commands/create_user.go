package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"

	"app/domain/account"
	"app/services"
	"app/usecase"
)

var errPasswordMismatch = errors.New("パスワードが一致しません")

type CreateUser struct{}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "利用者を作成する" }

func (*CreateUser) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "名前", console.Validate(func(s string) error {
		_, err := account.NewName(s)
		return err
	}))
	if err != nil {
		return err
	}

	email, err := c.Ask(ctx, "メールアドレス", console.Validate(func(s string) error {
		_, err := account.NewEmail(s)
		return err
	}))
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "パスワード", console.Hint("前後の空白は取り除かれます"), console.Validate(func(s string) error {
		_, err := account.NewPassword(s)
		return err
	}))
	if err != nil {
		return err
	}

	_, err = c.Secret(ctx, "パスワード（確認）", console.Validate(func(s string) error {
		if s != password {
			return errPasswordMismatch
		}
		return nil
	}))
	if err != nil {
		return err
	}

	err = services.From(ctx).CreateUser.Execute(ctx, usecase.CreateUserInput{
		Name:     name,
		Email:    email,
		Password: password,
	})
	if errors.Is(err, account.ErrEmailTaken) {
		c.Error(err.Error())
		return console.Exit(1)
	}
	if err != nil {
		return err
	}

	c.Success("利用者を作成しました")

	return nil
}
